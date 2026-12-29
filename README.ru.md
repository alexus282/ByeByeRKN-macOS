> [!WARNING]
> **0.8.1 · Первая тестовая версия**
> У приложения нет подписи Apple Developer ID и нотариального заверения Apple. Сборка подписана локально (ad hoc). Продолжайте, только если доверяете источнику и сверили контрольную сумму.
>
> 1. Откройте DMG, перетащите **ByeByeRKN** в **«Программы»**, извлеките диск и запустите приложение из этой папки.
> 2. Если macOS не может проверить разработчика, закройте предупреждение. В **«Системных настройках» → «Конфиденциальность и безопасность»** найдите ByeByeRKN и нажмите **«Всё равно открыть»** или **«Подтвердить вход»**, затем **«Открыть»**. При сообщении о повреждении файла или вредоносном ПО остановитесь.
> 3. При первом запуске **введите пароль администратора Mac в системном окне macOS** для установки помощника VPN. Приложение не получает пароль. Если macOS попросит, разрешите фоновую работу в «Объектах входа».

<p align="center">
  <a href="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/locale/ru-ru/macos-sequoia-app-not-opened-could-not-verify-free-from-malware.png"><img src="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/locale/ru-ru/macos-sequoia-app-not-opened-could-not-verify-free-from-malware.png" width="19%" alt="Предупреждение macOS о непроверенном приложении"></a>
  <a href="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/locale/ru-ru/macos-sequoia-system-settings-privacy-and-security-open-app-anyway.png"><img src="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/locale/ru-ru/macos-sequoia-system-settings-privacy-and-security-open-app-anyway.png" width="42%" alt="Кнопка открытия приложения в разделе конфиденциальности и безопасности macOS"></a>
  <a href="docs/art/helper-ru.png"><img src="docs/art/helper-ru.png" width="25%" alt="Установленный системный помощник в настройках ByeByeRKN"></a>
  <br>
  <a href="https://support.apple.com/ru-ru/102445">Примеры окон Apple</a> · <a href="docs/art/helper-ru.png">Настройки помощника</a>
</p>

<p align="center">
  <img src="docs/art/readme.webp" width="175" alt="ByeByeRKN">
</p>

<h1 align="center">ByeByeRKN для macOS</h1>

<p align="center">
  <a href="README.md">English</a> · <a href="README.fa.md">فارسی</a> · Русский
</p>

<p align="center">
  <a href="https://github.com/alexus282/ByeByeRKN-macOS/releases/tag/v0.8.1"><img src="https://img.shields.io/github/v/release/alexus282/ByeByeRKN-macOS?include_prereleases&amp;color=blue" alt="0.8.1 · pre-release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-orange" alt="Apache 2.0"></a>
  <a href="https://github.com/alexus282/ByeByeRKN-macOS"><img src="https://img.shields.io/github/languages/code-size/alexus282/ByeByeRKN-macOS?color=blue" alt="Code size"></a>
</p>

ByeByeRKN — VPN-клиент с открытым исходным кодом для Mac. Подключайтесь к Cloudflare WARP через AmneziaWG или запускайте Psiphon поверх WARP, чтобы выбрать страну выхода. Управлять подключением можно из строки меню macOS.

**macOS 13 Ventura и новее** · Apple Silicon и Intel · [Android](https://github.com/alexus282/ByeByeRKN) · [Telegram](https://t.me/ByeByeRKN_android)

**[Скачать DMG · 0.8.1](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.dmg)** · [Скачать ZIP](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.zip) · [Описание релиза](https://github.com/alexus282/ByeByeRKN-macOS/releases/tag/v0.8.1)

<details>
<summary>Как проверить файл</summary>

До открытия DMG сравните результат с SHA-256 ниже. Контрольная сумма ZIP лежит отдельно на странице релиза.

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
  <a href="docs/art/psiphon-ru.png"><img src="docs/art/psiphon-ru.png" width="100%" alt="Маршрут Psiphon через WARP до Германии и общий пинг"></a>
  <br>
  <a href="docs/art/warp-ru.png"><img src="docs/art/warp-ru.png" width="32.5%" alt="Подключение WARP с одной точкой выхода на карте"></a>
  <a href="docs/art/details-ru.png"><img src="docs/art/details-ru.png" width="32.5%" alt="Задержка WARP, Psiphon и всего маршрута"></a>
  <a href="docs/art/settings-ru.png"><img src="docs/art/settings-ru.png" width="32.5%" alt="Настройки AmneziaWG, DNS, переподключения и сброса сервера"></a>
</p>

_На скриншотах интерфейс 0.8.1 с тестовыми данными. IP-адреса скрыты. Скорость и пинг приведены для примера._

## Возможности

- **Поиск сервера WARP.** Приложение регистрирует устройство в Cloudflare и проверяет маршруты. Кнопка «Сбросить сервер» запускает новый поиск при следующем подключении.
- **Выбор страны Psiphon.** Доступны 12 стран и автоматический режим со сравнением задержки и скорости. При первом запуске выбрана Германия.
- **Карта и статистика.** На глобусе видны точка выхода, дата-центр WARP и трафик. Нажмите на дата-центр, чтобы увидеть задержку каждого участка. Общий пинг в режиме Psiphon показывает время до первого байта ответа через оба туннеля по уже установленному HTTPS-соединению.
- **Строка меню.** Подключайтесь, отключайтесь и меняйте режим без открытия главного окна. В настройках можно включить подключение при запуске и показ скорости рядом со щитом.
- **Настройки WARP.** Выберите DNS, смените профиль AmneziaWG или включите экспериментальный MTProxy для Telegram. Язык интерфейса меняется в настройках без переподключения.

## Частые вопросы

### Можно ли выбрать страну в WARP?

Для WARP страну определяет Cloudflare. Выбрать её вручную можно в режиме Psiphon через WARP. Оба режима требуют рабочего маршрута WARP.

### Придётся ли каждый раз вводить пароль?

После установки и одобрения помощник сам настраивает сеть по запросу, в том числе после перезапуска Mac. При смене сборки может потребоваться обновление помощника. Если вы отменили установку, откройте «Настройки» → «Приложение» → «Системный помощник» → «Установить».

### Блокируется ли трафик при обрыве VPN?

В этой версии нет kill switch. Во время переподключения трафик может идти через обычное соединение. Раздельная маршрутизация по приложениям, MASQUE и WARP+ пока недоступны.

### Какие данные передаются по сети?

Cloudflare обрабатывает регистрацию WARP, проверку соединения и определение положения по IP, которое можно отключить. Приложение проверяет обновления подписанного каталога серверов на GitHub. Psiphon получает список серверов через WARP. При включении прокси Telegram загружается сторонний список MTProxy. Ключ и токен WARP хранятся локально в settings.json вне Связки ключей. Не передавайте этот файл.

[Подробное руководство](GUIDE.ru.md) · [Сообщить об ошибке](https://github.com/alexus282/ByeByeRKN-macOS/issues/new)

Укажите версию macOS, процессор, режим и этап, на котором возникла ошибка. Удалите IP-адреса, токены, ключи и имена пользователей.

## Сборка и лицензии

Для сборки на Mac нужны Go 1.26.3 или новее, Python 3, Git и Xcode Command Line Tools. Скрипт загружает закреплённую версию Psiphon и применяет изменения из `tools/psiphonpatch`.

```sh
git clone https://github.com/alexus282/ByeByeRKN-macOS.git
cd ByeByeRKN-macOS
python3 build.py
python3 check_macos.py
```

Код ByeByeRKN распространяется по лицензии Apache 2.0. Модифицированный Psiphon Tunnel Core поставляется отдельной программой по GPL-3.0-or-later.

[Apache 2.0](LICENSE) · [Сторонние компоненты](THIRD_PARTY_NOTICES.md) · [Исходники приложения](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-source.zip) · [Исходники Psiphon с изменениями](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/psiphon-tunnel-core-515c9365b86d-ByeByeRKN-0.8.1.zip)

Независимый проект. Не связан с Cloudflare, Amnezia, Psiphon или Telegram.
