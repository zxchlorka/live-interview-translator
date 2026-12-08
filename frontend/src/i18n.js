// UI strings, ru and en. Keys are short and stable; add new ones to both.
const ru = {
  appTitle: 'Live Translator',
  settings: 'Настройки',
  // onboarding
  stepKey: 'Ключ', stepSound: 'Звук', stepLang: 'Языки и режим',
  keyTitle: 'Ключ провайдера',
  keyLead: 'Перевод работает на твоём ключе Gemini. Ключ хранится в системной связке ключей и никуда, кроме Google, не уходит.',
  provider: 'Провайдер', apiKey: 'API-ключ', getKey: 'Где взять ключ',
  check: 'Проверить', checking: 'Проверяю…', keyOk: 'ключ работает', keySaved: 'Ключ уже сохранён. Введи новый, чтобы заменить.',
  soundTitle: 'Настроим звук',
  soundLead: 'Перевод твоей речи пойдёт в звонок через виртуальный микрофон. Твой живой голос туда не попадает.',
  yourMic: 'Твой микрофон', theirSound: 'Звук собеседника', systemDefault: 'Системный по умолчанию',
  allSound: 'Весь системный звук', appSound: 'Приложение: {name}',
  headphones: 'Нужны наушники: без них голос собеседника из динамиков попадёт в твой микрофон.',
  langTitle: 'Языки и режим', langLead: 'Всё это можно поменять в любой момент.',
  myLang: 'Твой язык', theirLang: 'Язык собеседника',
  howToSpeak: 'Как говорить в звонок', voice: 'Голос перевода',
  voiceEcho: 'Эхо моего голоса', voicePreset: 'Пресет: {name}',
  back: 'Назад', next: 'Далее', done: 'Готово',
  // modes
  modeAlways: 'Всегда', modeHotkey: 'Хоткей {key}', modePrompter: 'Суфлёр',
  // home
  ready: 'Готово к созвону', readyLead: 'Нажми «Начать» и переключайся в звонок.',
  notReady: 'Почти готово', notReadyLead: 'Остался один шаг — добавь ключ.',
  languages: 'Языки', change: 'Сменить', toCall: 'В звонок',
  pickInCall: 'В звонилке выбери его микрофоном',
  start: 'Начать', starting: 'Подключаюсь…',
  checkVoice: 'Проверить голос', checkStop: 'Остановить проверку', checkConnecting: 'Подключаюсь…',
  checkSpeak: 'Говори: перевод придёт в наушники.',
  checkPaid: 'Проверка идёт через твой ключ Gemini и стоит денег: около 4 центов за минуту. Через минуту остановится сама. Слушай в наушниках: из динамиков перевод попадёт обратно в микрофон.',
  checkEnded: 'Проверка остановилась через минуту.',
  recent: 'НЕДАВНИЕ СОЗВОНЫ', noCalls: 'Здесь появятся созвоны с разбором.',
  // live
  live: 'LIVE', connecting: 'ПОДКЛЮЧЕНИЕ…', reconnecting: 'СВЯЗЬ…', offline: 'НЕТ СВЯЗИ', error: 'ОШИБКА', stopped: 'СТОП',
  opacity: 'Прозрачность', pin: 'Поверх всех окон', collapse: 'Свернуть в строку', expand: 'Развернуть ленту',
  stop: 'Стоп', them: 'Он', me: 'Ты',
  bannerReconnecting: 'Субтитры собеседника переподключаются. Твоя речь идёт в звонок как обычно.',
  bannerOffline: 'Нет связи с переводчиком. Пробую снова раз в 10 секунд.',
  feedEmpty: 'Жду речь собеседника.\nВключи звук в звонилке.',
  hintHold: 'Зажми', hintSpeak: 'и говори', hintAlways: 'Всё сказанное идёт в звонок',
  hintPrompter: 'Суфлёр: читаешь сам, в звонок ничего не идёт',
  // errors
  'err.auth': 'Ключ не принят. Проверь его в Google AI Studio.',
  'err.quota': 'Кончилась квота или не подключена оплата в Google AI Studio.',
  'err.permission': 'Нет доступа к звуку. Разреши «Запись экрана и системного звука» и «Микрофон» в Системных настройках → Конфиденциальность и безопасность, потом перезапусти приложение.',
  'err.no_key': 'Сначала добавь ключ.',
  'err.empty': 'Вставь ключ.',
  'warn.hotkey': 'Хоткей не работает: нужен «Универсальный доступ». Открой настройки и включи переключатель у interp. Хоткей заработает сам, перезапуск не нужен.',
  openSettings: 'Открыть настройки',
  meStopped: 'Перевод твоей речи остановлен: {err}',
  vmicTitle: 'Виртуальный микрофон — {name}', vmicFound: 'Установлен, устройство найдено',
  vmicMissing: 'Виртуальный микрофон не найден', vmicMissingLead: 'Без него перевод твоей речи не попадёт в звонок. Субтитры собеседника работают и так.',
  install: 'Установить {name}', recheck: 'Проверить снова', found: 'найден', notFound: 'не найден',
  pickMic: 'В Zoom, Meet или Telegram выбери микрофоном {name}',
  'warn.no_virtual_mic': 'Виртуальный микрофон не найден: собеседник не услышит перевод твоей речи.',
  'warn.virtual_mic_unused': 'Звонилка пока не слушает {name}. Выбери его микрофоном в настройках звонка.',
  'warn.mic_is_cable': 'Твой микрофон — это сам виртуальный кабель. Перевод твоей речи выключен: выбери настоящий микрофон в настройках.',
  'warn.source_silent': 'В источнике звука тишина уже 15 секунд. Проверь, что звук звонка идёт из выбранного приложения.',
  hintsLink: 'Как выбрать микрофон в звонилке', hintsTitle: 'Микрофон в звонилке',
  hintsLead: 'Выбери {mic} микрофоном и выключи шумоподавление: оно режет синтезированный голос.',
  fallback: 'Сделать виртуальный микрофон системным на время созвона',
  fallbackHint: 'Для звонилок без выбора микрофона. После «Стоп» вернётся твой микрофон.',
  allTabs: '{name} — все вкладки',
  history: '← История', exportMd: 'Markdown', copyAI: 'Скопировать для ИИ', copied: 'Скопировано',
  tabReview: 'Разбор', tabTranscript: 'Транскрипт', short: 'КОРОТКО', weakTitle: 'СЛАБЫЕ МЕСТА',
  agreements: 'ДОГОВОРЁННОСТИ', questions: 'ВОПРОСЫ · {n}', better: 'Лучше:', noAgreements: 'Договорённостей не было.',
  min: '{n} мин', lines: '{n} реплик', unfinished: 'не завершён',
  reviewing: 'Готовлю разбор…', noReview: 'Разбора пока нет.', makeReview: 'Сделать разбор',
  'err.review': 'Разбор не получился: {err}',
  del: 'Удалить', delSure: 'Точно удалить?', saved: 'Сохранено: {path}',
  toCallLang: 'В звонок · {lang}', tagSent: 'ушло в звонок', tagSending: 'идёт в звонок', tagRead: 'прочитай вслух',
}

const en = {
  appTitle: 'Live Translator',
  settings: 'Settings',
  stepKey: 'Key', stepSound: 'Sound', stepLang: 'Languages & mode',
  keyTitle: 'Provider key',
  keyLead: 'Translation runs on your own Gemini key. It is kept in the system keychain and goes nowhere but Google.',
  provider: 'Provider', apiKey: 'API key', getKey: 'Get a key',
  check: 'Check', checking: 'Checking…', keyOk: 'key works', keySaved: 'A key is already saved. Enter a new one to replace it.',
  soundTitle: 'Set up sound',
  soundLead: 'Your translated speech goes to the call through a virtual microphone. Your live voice never does.',
  yourMic: 'Your microphone', theirSound: 'Other side’s sound', systemDefault: 'System default',
  allSound: 'All system audio', appSound: 'App: {name}',
  headphones: 'Use headphones: otherwise the other side’s voice leaks from the speakers into your mic.',
  langTitle: 'Languages & mode', langLead: 'You can change all of this at any time.',
  myLang: 'Your language', theirLang: 'Their language',
  howToSpeak: 'How you speak into the call', voice: 'Translation voice',
  voiceEcho: 'Echo my voice', voicePreset: 'Preset: {name}',
  back: 'Back', next: 'Next', done: 'Done',
  modeAlways: 'Always', modeHotkey: 'Hotkey {key}', modePrompter: 'Prompter',
  ready: 'Ready for the call', readyLead: 'Press Start and switch to your call.',
  notReady: 'Almost there', notReadyLead: 'One step left — add your key.',
  languages: 'Languages', change: 'Change', toCall: 'Into the call',
  pickInCall: 'Pick it as the microphone in your call app',
  start: 'Start', starting: 'Connecting…',
  checkVoice: 'Test my voice', checkStop: 'Stop the test', checkConnecting: 'Connecting…',
  checkSpeak: 'Speak: the translation plays in your headphones.',
  checkPaid: 'The test runs on your Gemini key and is not free: about 4 cents a minute. It stops by itself after a minute. Use headphones: from speakers the translation leaks back into the mic.',
  checkEnded: 'The test stopped after a minute.',
  recent: 'RECENT CALLS', noCalls: 'Calls with their reviews will show up here.',
  live: 'LIVE', connecting: 'CONNECTING…', reconnecting: 'RECONNECTING…', offline: 'OFFLINE', error: 'ERROR', stopped: 'STOPPED',
  opacity: 'Opacity', pin: 'Always on top', collapse: 'Collapse to a strip', expand: 'Expand',
  stop: 'Stop', them: 'Them', me: 'You',
  bannerReconnecting: 'Their subtitles are reconnecting. Your speech still goes into the call.',
  bannerOffline: 'No connection to the translator. Retrying every 10 seconds.',
  feedEmpty: 'Waiting for the other side to speak.\nTurn the call sound on.',
  hintHold: 'Hold', hintSpeak: 'and speak', hintAlways: 'Everything you say goes into the call',
  hintPrompter: 'Prompter: you read it out, nothing goes into the call',
  'err.auth': 'The key was rejected. Check it in Google AI Studio.',
  'err.quota': 'Quota is used up or billing is not set up in Google AI Studio.',
  'err.permission': 'No access to audio. Allow “Screen & System Audio Recording” and “Microphone” in System Settings → Privacy & Security, then restart the app.',
  'err.no_key': 'Add a key first.',
  'err.empty': 'Paste a key.',
  'warn.hotkey': 'The hotkey needs Accessibility access. Open Settings and turn on the switch next to interp. It starts working on its own, no restart needed.',
  openSettings: 'Open Settings',
  meStopped: 'Translation of your speech stopped: {err}',
  vmicTitle: 'Virtual microphone — {name}', vmicFound: 'Installed, device found',
  vmicMissing: 'Virtual microphone not found', vmicMissingLead: 'Without it your translated speech won’t reach the call. Their subtitles work anyway.',
  install: 'Install {name}', recheck: 'Check again', found: 'found', notFound: 'not found',
  pickMic: 'In Zoom, Meet or Telegram pick {name} as the microphone',
  'warn.no_virtual_mic': 'No virtual microphone: the other side won’t hear your translated speech.',
  'warn.virtual_mic_unused': 'Your call app isn’t listening to {name} yet. Pick it as the microphone in the call settings.',
  'warn.mic_is_cable': 'Your microphone is the virtual cable itself. Translation of your speech is off: pick your real mic in settings.',
  'warn.source_silent': 'The sound source has been silent for 15 seconds. Check that the call audio comes from the chosen app.',
  hintsLink: 'How to pick the mic in your call app', hintsTitle: 'Microphone in the call app',
  hintsLead: 'Pick {mic} as the microphone and turn noise suppression off: it cuts the synthesized voice.',
  fallback: 'Make the virtual mic the system default during calls',
  fallbackHint: 'For call apps without a mic choice. Your mic comes back after Stop.',
  allTabs: '{name} — all tabs',
  history: '← History', exportMd: 'Markdown', copyAI: 'Copy for AI', copied: 'Copied',
  tabReview: 'Review', tabTranscript: 'Transcript', short: 'IN SHORT', weakTitle: 'WEAK SPOTS',
  agreements: 'AGREEMENTS', questions: 'QUESTIONS · {n}', better: 'Better:', noAgreements: 'No agreements.',
  min: '{n} min', lines: '{n} lines', unfinished: 'not finished',
  reviewing: 'Preparing the review…', noReview: 'No review yet.', makeReview: 'Make a review',
  'err.review': 'The review failed: {err}',
  del: 'Delete', delSure: 'Delete for sure?', saved: 'Saved: {path}',
  toCallLang: 'Into the call · {lang}', tagSent: 'sent to the call', tagSending: 'going to the call', tagRead: 'read it aloud',
}

const dicts = { ru, en }
let lang = 'ru'

export function setLang(l) { lang = dicts[l] ? l : 'ru' }
export function getLang() { return lang }

export function t(key, vars = {}) {
  const s = dicts[lang][key] ?? ru[key] ?? key
  return s.replace(/\{(\w+)\}/g, (_, k) => vars[k] ?? '')
}

// Error code from the backend → readable text; unknown codes pass through.
export function errText(code) {
  if (!code) return ''
  const k = 'err.' + code
  return dicts[lang][k] ? t(k) : code
}

export const LANGS = [
  ['ru', 'Русский'], ['en', 'English'], ['de', 'Deutsch'], ['fr', 'Français'], ['es', 'Español'],
  ['it', 'Italiano'], ['pt-BR', 'Português (BR)'], ['uk', 'Українська'], ['pl', 'Polski'], ['tr', 'Türkçe'],
  ['nl', 'Nederlands'], ['kk', 'Қазақша'], ['zh-Hans', '中文 (简体)'], ['ja', '日本語'], ['ko', '한국어'],
  ['ar', 'العربية'], ['hi', 'हिन्दी'],
]

export const VOICES = ['Kore', 'Puck', 'Charon', 'Fenrir', 'Aoede', 'Leda', 'Orus', 'Zephyr']

export function langName(code) {
  return (LANGS.find(([c]) => c === code) || [code, code])[1]
}

export function hotkeyLabel(spec) {
  return (spec || '').replace('Option', '⌥').replace('Ctrl', 'Ctrl').replace(/\+/g, ' ')
}
