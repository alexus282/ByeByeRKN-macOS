<p align="center">
  <img src="docs/art/readme.webp" width="175" alt="ByeByeRKN">
</p>

<h1 align="center">‏ByeByeRKN برای macOS</h1>

<p align="center">
  <a href="README.md">English</a> · فارسی · <a href="README.ru.md">Русский</a>
</p>

<p align="center">
  <a href="https://github.com/alexus282/ByeByeRKN-macOS/releases/tag/v0.8.1"><img src="https://img.shields.io/github/v/release/alexus282/ByeByeRKN-macOS?include_prereleases&amp;color=blue" alt="0.8.1 · pre-release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-orange" alt="Apache 2.0"></a>
  <a href="https://github.com/alexus282/ByeByeRKN-macOS"><img src="https://img.shields.io/github/languages/code-size/alexus282/ByeByeRKN-macOS?color=blue" alt="Code size"></a>
</p>

> [!WARNING]
> **‏نسخهٔ ۰٫۸٫۱ · اولین نسخهٔ آزمایشی**
> ‏این برنامه امضای Developer ID و تأییدیهٔ اپل را ندارد و فقط به‌صورت محلی (ad hoc) امضا شده است. تنها در صورتی ادامه دهید که به منبع اعتماد دارید و صحت فایل را بررسی کرده‌اید.
>
> 1. ‏فایل DMG را باز کنید، **ByeByeRKN** را به پوشهٔ **Applications** بکشید، دیسک را جدا کنید و برنامه را از همین پوشه اجرا کنید.
> 2. ‏اگر macOS نتوانست هویت توسعه‌دهنده را تأیید کند، هشدار را ببندید. در **System Settings → Privacy & Security** نام ByeByeRKN را پیدا کنید و **Open Anyway** و سپس **Open** را بزنید. اگر پیام خرابی فایل یا بدافزار دیدید، ادامه ندهید.
> 3. ‏در اولین اجرا برای نصب دستیار VPN، **رمز عبور مدیر مک را در پنجرهٔ خود macOS وارد کنید**. برنامه به رمز عبور دسترسی ندارد. در صورت درخواست، در بخش Login Items اجازهٔ اجرا در پس‌زمینه را بدهید.

<p align="center">
  <a href="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-app-not-opened-could-not-verify-free-from-malware.png"><img src="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-app-not-opened-could-not-verify-free-from-malware.png" width="19%" alt="هشدار macOS دربارهٔ برنامهٔ تأییدنشده"></a>
  <a href="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-system-settings-privacy-and-security-open-app-anyway.png"><img src="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-system-settings-privacy-and-security-open-app-anyway.png" width="42%" alt="دکمهٔ Open Anyway در تنظیمات امنیتی macOS"></a>
  <a href="docs/art/helper-fa.png"><img src="docs/art/helper-fa.png" width="25%" alt="دستیار سیستم نصب‌شده در تنظیمات ByeByeRKN"></a>
  <br>
  <a href="https://support.apple.com/en-us/102445">نمونهٔ پنجره‌های اپل</a> · <a href="docs/art/helper-fa.png">تنظیمات دستیار</a>
</p>

‏برنامهٔ ByeByeRKN یک کلاینت متن‌باز VPN برای مک است. با AmneziaWG به Cloudflare WARP وصل شوید یا برای انتخاب کشور خروجی، سایفون (Psiphon) را از طریق WARP اجرا کنید. اتصال را از نوار منوی macOS مدیریت کنید.

**macOS 13 Ventura یا جدیدتر** · Apple Silicon و Intel · [Android](https://github.com/alexus282/ByeByeRKN) · [Telegram](https://t.me/ByeByeRKN_android)

**[دانلود DMG · 0.8.1](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.dmg)** · [دانلود ZIP](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.zip) · [یادداشت‌های انتشار](https://github.com/alexus282/ByeByeRKN-macOS/releases/tag/v0.8.1)

<details>
<summary>بررسی فایل دانلودشده</summary>

‏پیش از باز کردن DMG، نتیجهٔ فرمان را با مقدار SHA-256 زیر مقایسه کنید. مقدار مربوط به ZIP جداگانه در صفحهٔ انتشار قرار دارد.

```sh
cd ~/Downloads
shasum -a 256 ByeByeRKN-macOS-0.8.1-universal.dmg
```

```text
e68927409d606fdda3eac000b01f23a02f2d7d36eaf6d418c918394c46ffa2c7
```

[DMG SHA-256](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.dmg.sha256) · [ZIP SHA-256](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.zip.sha256)

</details>

<p align="center">
  <a href="docs/art/psiphon-fa.png"><img src="docs/art/psiphon-fa.png" width="100%" alt="مسیر سایفون از طریق WARP به آلمان و پینگ کل"></a>
  <br>
  <a href="docs/art/warp-fa.png"><img src="docs/art/warp-fa.png" width="32.5%" alt="اتصال WARP با یک نقطهٔ خروج روی نقشه"></a>
  <a href="docs/art/details-fa.png"><img src="docs/art/details-fa.png" width="32.5%" alt="جزئیات پینگ WARP، سایفون و کل مسیر"></a>
  <a href="docs/art/settings-fa.png"><img src="docs/art/settings-fa.png" width="32.5%" alt="تنظیمات AmneziaWG، DNS، اتصال مجدد و بازنشانی سرور"></a>
</p>

_‏تصاویر رابط نسخهٔ ۰٫۸٫۱ با داده‌های نمونه گرفته شده‌اند. نشانی‌های IP پنهان هستند و اعداد سرعت و پینگ صرفاً نمونه‌اند._

## امکانات

- ‏**جستجوی سرور WARP** — برنامه دستگاه را در Cloudflare ثبت می‌کند و مسیرها را می‌سنجد. با بازنشانی سرور، جستجوی تازه در اتصال بعدی انجام می‌شود.
- ‏**انتخاب کشور سایفون** — یکی از ۱۲ کشور را انتخاب کنید یا از حالت خودکار برای مقایسهٔ تأخیر و سرعت استفاده کنید. کشور پیش‌فرض آلمان است.
- ‏**نقشه و آمار** — نقطهٔ خروج، مرکز دادهٔ WARP و ترافیک زنده را ببینید. با کلیک روی مرکز داده، پینگ هر بخش نمایش داده می‌شود. در حالت سایفون پینگ کل، زمان دریافت اولین بایت پاسخ از طریق هر دو تونل روی اتصال HTTPS برقرارشده است.
- ‏**نوار منو** — بدون باز کردن پنجرهٔ اصلی، اتصال را قطع یا برقرار کنید و حالت اتصال را تغییر دهید. امکان اتصال هنگام اجرا و نمایش سرعت کنار سپر وجود دارد.
- ‏**تنظیمات WARP** — می‌توانید DNS و پروفایل AmneziaWG را تغییر دهید یا پروکسی آزمایشی MTProxy تلگرام را فعال کنید. زبان رابط بدون قطع اتصال تغییر می‌کند.

## پرسش‌های متداول

### آیا در حالت WARP می‌توان کشور را انتخاب کرد؟

‏کشور خروجی WARP را Cloudflare تعیین می‌کند. برای انتخاب دستی کشور از سایفون روی WARP استفاده کنید. هر دو حالت به یک مسیر فعال WARP نیاز دارند.

### آیا هر بار باید رمز عبور وارد کنم؟

‏پس از نصب و تأیید دستیار، حتی بعد از اجرای دوبارهٔ برنامه تنظیمات شبکه به‌طور خودکار انجام می‌شود. نسخهٔ جدید ممکن است به به‌روزرسانی دستیار نیاز داشته باشد. اگر نصب را لغو کردید، به تنظیمات ← برنامه ← دستیار سیستم ← نصب بروید.

### آیا هنگام قطع VPN ترافیک مسدود می‌شود؟

‏این نسخه کلید قطع اضطراری (kill switch) ندارد. هنگام اتصال مجدد ممکن است ترافیک از مسیر عادی عبور کند. مسیریابی جداگانهٔ برنامه‌ها، MASQUE و WARP+ هنوز پشتیبانی نمی‌شوند.

### چه اطلاعاتی از مک خارج می‌شود؟

‏ثبت WARP، بررسی اتصال و مکان‌یابی اختیاری از روی IP از طریق Cloudflare انجام می‌شود. برنامه فهرست امضاشدهٔ سرورها را در GitHub بررسی می‌کند. سایفون فهرست سرورها را از طریق WARP می‌گیرد. فعال کردن پروکسی تلگرام باعث دریافت فهرست MTProxy از یک منبع دیگر می‌شود. کلید و توکن WARP در فایل محلی settings.json خارج از Keychain نگهداری می‌شوند. این فایل را به اشتراک نگذارید.

[راهنمای کامل به زبان روسی](GUIDE.ru.md) · [گزارش مشکل](https://github.com/alexus282/ByeByeRKN-macOS/issues/new)

‏نسخهٔ macOS، پردازنده، حالت اتصال و مرحله‌ای را که مشکل رخ داد بنویسید. آدرس‌های IP، توکن‌ها، کلیدها و نام کاربری را حذف کنید.

## ساخت و مجوزها

‏برای ساخت روی مک به Go 1.26.3 یا جدیدتر، Python 3، Git و Xcode Command Line Tools نیاز دارید. اسکریپت نسخهٔ مشخصی از سایفون را دریافت می‌کند و تغییرات `tools/psiphonpatch` را اعمال می‌کند.

```sh
git clone https://github.com/alexus282/ByeByeRKN-macOS.git
cd ByeByeRKN-macOS
python3 build.py
python3 check_macos.py
```

‏کد ByeByeRKN با مجوز Apache 2.0 منتشر می‌شود. نسخهٔ تغییر‌یافتهٔ Psiphon Tunnel Core برنامه‌ای جداگانه با مجوز GPL-3.0-or-later است.

[Apache 2.0](LICENSE) · [اجزای شخص ثالث](THIRD_PARTY_NOTICES.md) · [کد منبع برنامه](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-source.zip) · [کد منبع سایفون با تغییرات](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/psiphon-tunnel-core-515c9365b86d-ByeByeRKN-0.8.1.zip)

‏این پروژه مستقل است و به Cloudflare، Amnezia، سایفون یا تلگرام وابسته نیست.
