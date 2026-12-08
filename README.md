# Live Interview Translator

[Русский](#русский) · [English](#english)

## Русский

Синхронный переводчик для созвонов и собеседований на чужом языке. Работает с Zoom, Google Meet, Телемостом, Discord, Telegram и любой другой звонилкой.

- Речь собеседника идёт субтитрами в маленьком окне поверх звонка.
- Твоя речь переводится, и собеседник слышит перевод голосом. Твой живой голос в звонок не попадает.
- После созвона приложение делает разбор: резюме, договорённости, вопросы и слабые ответы. Весь созвон можно выгрузить в Markdown или скопировать готовым промптом для любого ИИ-чата.

Перевод делает Gemini Live (`gemini-4-live-translate`) на твоём ключе Google AI Studio. Своих серверов у приложения нет.

### Установка

Скачай последний релиз на странице [Releases](../../releases):

- macOS 14 и новее: `Live-Interview-Translator-…-macos.dmg`. Перетащи `interp.app` в «Программы».
- Windows 10 и 11: `Live-Interview-Translator-…-windows-setup.exe`.

**macOS не даёт открыть приложение.** Сборка не подписана. При первом запуске macOS покажет предупреждение. Открой «Системные настройки → Конфиденциальность и безопасность» и нажми «Всё равно открыть».

### Разрешения на macOS

| Разрешение | Зачем |
|---|---|
| Микрофон | слушать тебя |
| Запись экрана и системного звука | слушать собеседника. Видео приложение не записывает |
| Универсальный доступ | только для режима «Хоткей»: глобальное сочетание клавиш |

После выдачи разрешения перезапусти приложение.

### Виртуальный микрофон

Перевод твоей речи попадает в звонок через виртуальный аудиокабель:

- macOS: [BlackHole 2ch](https://existential.audio/blackhole/). Кнопка «Установить» в приложении запускает `brew install --cask blackhole-2ch`. Без Homebrew кнопка откроет сайт BlackHole.
- Windows: [VB-Cable](https://vb-audio.com/Cable/). Скачай установщик с сайта VB-Audio и запусти его от администратора.

Затем в звонилке выбери микрофоном `BlackHole 2ch` (на Windows — `CABLE Output`). Выключи там шумоподавление: оно глушит голос перевода. Подсказки для популярных звонилок есть в приложении: ссылка «Как выбрать микрофон в звонилке».

Без кабеля субтитры собеседника тоже работают.

Нужны наушники. Без них голос собеседника из динамиков попадёт в твой микрофон.

### Ключ Gemini

1. Открой [Google AI Studio](https://aistudio.google.com/apikey) и создай API-ключ.
2. Вставь ключ в приложение. Приложение сразу проверит ключ.

Перевод оплачивается по тарифам Google, цены — на странице [ai.google.dev/pricing](https://ai.google.dev/pricing). Во время созвона работают две сессии. Твою речь переводит `gemini-4-live-translate`, голосом. Речь собеседника записывает `gemini-3.5-transcribe-live`, а каждую фразу переводит `gemini-3.5-flash-lite`: для субтитров это в 4 раза дешевле.

### Режимы

- **Всегда.** Всё, что ты говоришь, переводится и уходит в звонок.
- **Хоткей.** Перевод идёт, только пока ты держишь `⌥ Space` (на Windows — `Ctrl+Shift+Space`).
- **Суфлёр.** Перевод твоей речи виден только тебе, и ты читаешь его вслух сам. В звонок ничего не уходит.

### Проверка голоса

Кнопка «Проверить голос» есть на главном экране и в настройках голоса. Говори в микрофон, и перевод твоей речи придёт в твои наушники. Так слышно, как тебя услышит собеседник. Проверка идёт через твой ключ Gemini, поэтому она не бесплатна: около 4 центов за минуту. Через минуту проверка остановится сама.

### Приватность

- Звук уходит только в Google, к выбранной модели перевода. Звук приложение не записывает и не хранит.
- Ключ хранится в системной связке ключей (Keychain на macOS, Credential Manager на Windows). В файлы и логи ключ не попадает.
- История созвонов (текст и разборы) хранится только на твоём компьютере, в SQLite-файле в папке настроек приложения.

### Сборка из исходников

Нужны Go, Node.js и [Wails v2](https://wails.io/docs/gettingstarted/installation).

```sh
wails dev     # запуск в режиме разработки
go test ./... # тесты
wails build   # сборка в build/bin
```

### Лицензия

[MIT](LICENSE). Приложение не включает BlackHole и VB-Cable: их ставят отдельно, у них свои лицензии.

## English

A live interpreter for calls and job interviews in a foreign language. Works with Zoom, Google Meet, Discord, Telegram and any other call app.

- The other side's speech shows up as subtitles in a small window on top of the call.
- Your speech is translated, and the other side hears the translation as a voice. Your live voice never reaches the call.
- After the call you get a review: summary, agreements, questions, and weak answers. Export the call to Markdown or copy it as a ready prompt for any AI chat.

Translation runs on Gemini Live (`gemini-4-live-translate`) with your own Google AI Studio key. The app has no servers of its own.

### Install

Get the latest build from [Releases](../../releases):

- macOS 14+: `Live-Interview-Translator-…-macos.dmg`, drag `interp.app` into Applications.
- Windows 10/11: `Live-Interview-Translator-…-windows-setup.exe`.

**macOS refuses to open it.** The build is not signed. Open System Settings → Privacy & Security and click "Open Anyway".

### macOS permissions

| Permission | Why |
|---|---|
| Microphone | to hear you |
| Screen & System Audio Recording | to hear the other side; no video is recorded |
| Accessibility | Hotkey mode only: the global shortcut |

Restart the app after granting a permission.

### Virtual microphone

Your translated speech reaches the call through a virtual audio cable:

- macOS: [BlackHole 2ch](https://existential.audio/blackhole/). The in-app Install button runs `brew install --cask blackhole-2ch`, or opens the BlackHole site without Homebrew.
- Windows: [VB-Cable](https://vb-audio.com/Cable/). Download it from VB-Audio and run the installer as administrator.

Then pick `BlackHole 2ch` (Windows: `CABLE Output`) as the microphone in your call app and turn noise suppression off. The app has per-app hints: "How to pick the mic in your call app".

Their subtitles work without the cable. Use headphones, or their voice leaks from the speakers into your mic.

### Gemini key

Create an API key in [Google AI Studio](https://aistudio.google.com/apikey) and paste it into the app; it is checked right away. Usage is billed by Google: see [ai.google.dev/pricing](https://ai.google.dev/pricing). A call runs two sessions: `gemini-4-live-translate` voices your speech; the other side is transcribed by `gemini-3.5-transcribe-live` and each phrase is translated by `gemini-3.5-flash-lite`, about 4× cheaper for subtitles.

### Modes

- **Always**: everything you say is translated into the call.
- **Hotkey**: only while you hold `⌥ Space` (Windows: `Ctrl+Shift+Space`).
- **Prompter**: you see the translation and read it out yourself; nothing goes into the call.

### Voice test

"Test my voice" on the home screen and next to the voice setting plays the translation of your speech into your headphones, so you hear what the other side will hear. It runs on your Gemini key and is not free: about 4 cents a minute. It stops by itself after a minute.

### Privacy

- Audio goes only to Google, to the chosen translation model. The app never records or stores audio.
- The key lives in the system keychain (Keychain / Credential Manager), never in files or logs.
- Call history (text and reviews) stays on your computer in a local SQLite file.

### Build from source

Requires Go, Node.js and [Wails v2](https://wails.io/docs/gettingstarted/installation): `wails dev`, `go test ./...`, `wails build`.

### License

[MIT](LICENSE). BlackHole and VB-Cable are not bundled; they are installed separately under their own licenses.
