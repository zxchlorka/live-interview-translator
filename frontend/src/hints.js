// Where to pick the microphone and how to turn off noise suppression in
// popular call apps. {mic} is replaced with the virtual mic's name.
export const HINTS = [
  {
    name: 'Google Meet',
    ru: ['Во время звонка: ⋮ → Настройки → Аудио → Микрофон → {mic}.', 'Там же выключи «Шумоподавление», иначе Meet может глушить синтезированный голос.'],
    en: ['In a call: ⋮ → Settings → Audio → Microphone → {mic}.', 'Turn off “Noise cancellation” there, or Meet may mute the synthesized voice.'],
  },
  {
    name: 'Zoom',
    ru: ['Настройки → Аудио → Микрофон → {mic}. В браузере: «Аудио» → стрелка рядом с микрофоном.', '«Подавление фонового шума» поставь на «Низкий» или включи «Оригинальный звук».'],
    en: ['Settings → Audio → Microphone → {mic}. In the browser: the arrow next to the mic button.', 'Set “Suppress background noise” to Low, or turn on “Original sound”.'],
  },
  {
    name: 'Яндекс Телемост',
    ru: ['В звонке: шестерёнка → Микрофон → {mic}.', 'Если есть переключатель шумоподавления — выключи его.'],
    en: ['In a call: the gear icon → Microphone → {mic}.', 'If there is a noise suppression switch, turn it off.'],
  },
  {
    name: 'Discord',
    ru: ['Настройки пользователя → Голос и видео → Устройство ввода → {mic}.', 'Шумоподавление (Krisp) → «Нет». Режим ввода — «Голосовая активность».'],
    en: ['User Settings → Voice & Video → Input Device → {mic}.', 'Noise Suppression (Krisp) → None. Input mode — Voice Activity.'],
  },
  {
    name: 'Telegram Desktop',
    ru: ['Настройки → Звонки (или «Продвинутые» → «Звонки») → Микрофон → {mic}.', 'Если в звонке есть шумоподавление — выключи его.'],
    en: ['Settings → Calls (or Advanced → Calls) → Microphone → {mic}.', 'If the call has noise suppression, turn it off.'],
  },
  {
    name: 'Chrome / Edge',
    ru: ['Выбирай микрофон в настройках самой звонилки (Meet, Zoom). Если она берёт системный — значок камеры в адресной строке → «Управление» → Микрофон → {mic}.'],
    en: ['Pick the mic in the call app itself (Meet, Zoom). If it uses the default — camera icon in the address bar → Manage → Microphone → {mic}.'],
  },
  {
    name: 'Safari',
    ru: ['Safari не даёт выбрать микрофон для сайта: выбирай его в настройках звонилки. Если там нет выбора — включи ниже «Сделать виртуальный микрофон системным».'],
    en: ['Safari has no per-site mic choice: pick it in the call app. If it has none, turn on “Make the virtual mic the system default” below.'],
  },
  {
    name: 'Firefox',
    ru: ['Когда сайт спрашивает доступ к микрофону, выбери {mic} в окне запроса. Или в настройках звонилки.'],
    en: ['When the site asks for the microphone, pick {mic} in the prompt. Or in the call app settings.'],
  },
]

// Browsers capture all their tabs together: say so in the source list.
const BROWSERS = ['com.google.chrome', 'com.microsoft.edgemac', 'com.apple.safari', 'org.mozilla.firefox', 'company.thebrowser.browser', 'com.brave.browser', 'com.operasoftware.opera', 'ru.yandex.desktop.yandex-browser']

export function isBrowser(bundleID) {
  return BROWSERS.includes((bundleID || '').toLowerCase())
}
