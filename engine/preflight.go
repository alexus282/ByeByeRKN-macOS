package engine

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"

	"github.com/alexus282/ByeByeRKN-macOS/store"
	"github.com/amnezia-vpn/amneziawg-go/v3/device"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun/netstack"
)

type verifiedLink struct {
	core    *device.Device
	stack   *netstack.Net
	adapter *handoffTun
	exit    Exit
	mtu     int
}

func mtuOrder(saved int) []int {
	order := []int{1280, 1200, 1100}
	for i, size := range order {
		if saved == size {
			order[0], order[i] = size, order[0]
			break
		}
	}
	return order
}

func checkProblem(err error) string {
	if err == nil {
		return "Cloudflare вернул warp=off"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "тайм-аут HTTPS"
	}
	var cert *tls.CertificateVerificationError
	if errors.As(err, &cert) {
		return "ошибка сертификата HTTPS"
	}
	var networkError net.Error
	if errors.As(err, &networkError) {
		if networkError.Timeout() {
			return "тайм-аут сети"
		}
		return "ошибка подключения HTTPS"
	}
	return "некорректный ответ Cloudflare"
}

func statsOf(core *device.Device) Stats {
	raw, _ := core.IpcGet()
	return ParseIpcGet(raw)
}

// Test the actual data path while macOS still has its original routing table.
// Smaller IPv4 MTUs are worth trying only after a real AWG handshake.
func (r *Runner) preflight(ctx context.Context, route store.Candidate, peer netip.AddrPort, cfg net.ListenConfig, uapi string, v4, v6 netip.Addr, retry *bool) (*verifiedLink, error) {
	for i, mtu := range mtuOrder(route.MTU) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if i > 0 {
			if i == 1 && !*retry {
				break
			}
			*retry = false
		}
		r.working(fmt.Sprintf("Проверяю WARP · %s · MTU %d", route.Params.Mask, mtu))
		addrs := []netip.Addr{v4, v6}
		if mtu < 1280 {
			addrs = addrs[:1]
		}
		nic, stack, err := netstack.CreateNetTUN(addrs, []netip.Addr{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("1.0.0.1")}, mtu)
		if err != nil {
			return nil, err
		}
		adapter := newHandoff(nic)
		core, err := launchAWG(adapter, &scopedBind{config: cfg, peer: peer}, uapi)
		if err != nil {
			return nil, err
		}
		exit, err := tunnelTrace(ctx, stack.DialContext)
		stats := statsOf(core)
		if err == nil && exit.Warp && !stats.Handshake.IsZero() && ctx.Err() == nil {
			return &verifiedLink{core, stack, adapter, exit, mtu}, nil
		}
		core.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if stats.Handshake.IsZero() {
			r.working("Нет рукопожатия WARP · до настройки macOS")
			break
		}
		r.working("WARP ответил · " + checkProblem(err))
		if err == nil {
			break
		}
	}
	return nil, errNoWarp
}
