import './style.css'
import { t, errText, setLang, getLang, LANGS, VOICES, langName, hotkeyLabel } from './i18n.js'
import { HINTS, isBrowser } from './hints.js'
import * as Go from '../wailsjs/go/app/App.js'
import {
  EventsOn, Environment, WindowSetSize, WindowSetAlwaysOnTop, BrowserOpenURL,
} from '../wailsjs/runtime/runtime.js'

const root = document.querySelector('#app')

const st = {
  view: 'loading',     // onboarding | home | live
  step: 1,             // onboarding step 1..3
  settings: null,
  hasKey: false,
  keyInput: '',
  keyState: '',        // '' | checking | ok | <error code>
  inputs: [], sources: [], sourcesErr: '',
  lines: [],           // ordered; partial lines update in place by id
  status: 'connecting', statusErr: '',
  startErr: '', starting: false,
  startedAt: 0,
  strip: false, pinned: true, alpha: 1,
  level: { them: 0, me: 0 },
  meStatus: '', meErr: '', ptt: false, warnings: [],
  checking: false, checkErr: '', checkLine: null, checkEnded: false,
  vmic: '', preflight: [],
  calls: [], call: null, tab: 'review', reviewing: {}, reviewErr: {}, delSure: false, notice: '',
}

const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]))

const ICON = {
  gear: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/></svg>',
  drop: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3.5c3 3.6 5.5 6.6 5.5 9.5a5.5 5.5 0 0 1-11 0c0-2.9 2.5-5.9 5.5-9.5z"/><path d="M12 18.5a5.5 5.5 0 0 0 5.5-5.5H12z" fill="currentColor" stroke="none"/></svg>',
  pin: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 3.5h6l-1 5.5 3.5 3.5h-11L10 9z"/><path d="M12 12.5V20.5"/></svg>',
  collapse: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 14h14"/><path d="M9 9l3-3 3 3"/></svg>',
  expand: '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 10h14"/><path d="M9 15l3 3 3-3"/></svg>',
  mic: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5.5 11a6.5 6.5 0 0 0 13 0"/><path d="M12 17.5V21"/></svg>',
  eye: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 12s3.5-6.5 9.5-6.5 9.5 6.5 9.5 6.5-3.5 6.5-9.5 6.5S2.5 12 2.5 12z"/><circle cx="12" cy="12" r="2.5"/></svg>',
  check: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>',
  play: '<svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M8 5.5v13l10.5-6.5z"/></svg>',
  refresh: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" style="flex-shrink:0;margin-top:1px"><path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 4v7h-7"/></svg>',
  warn: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" style="flex-shrink:0;margin-top:1px"><path d="M12 4l9 16H3z"/><path d="M12 10v4"/><path d="M12 17.5v.5"/></svg>',
}

// ---------- views ----------

function render() {
  const v = { onboarding: viewOnboarding, home: viewHome, hints: viewHints, call: viewCall, live: st.strip ? viewStrip : viewLive }[st.view]
  root.innerHTML = v ? v() : ''
}

function langSelect(id, value) {
  return `<select class="select" id="${id}" data-change="${id}">${LANGS.map(([c, n]) =>
    `<option value="${c}" ${c === value ? 'selected' : ''}>${esc(n)}</option>`).join('')}</select>`
}

function modeSegment() {
  const m = st.settings.speechMode
  const opt = (val, label) => `<button role="radio" aria-checked="${m === val}" data-action="mode" data-value="${val}">${esc(label)}</button>`
  return `<div class="segmented" role="radiogroup" aria-label="${esc(t('howToSpeak'))}">
    ${opt('always', t('modeAlways'))}${opt('hotkey', t('modeHotkey', { key: hotkeyLabel(st.settings.hotkey) }))}${opt('prompter', t('modePrompter'))}
  </div>`
}

function sourceLabel(x) {
  if (!x.ID) return t('allSound')
  return t('appSound', { name: isBrowser(x.ID) ? t('allTabs', { name: x.Name }) : x.Name })
}

function sourceName(id) {
  return sourceLabel(st.sources.find((x) => x.ID === id) || { ID: id, Name: id })
}

function viewHints() {
  const mic = st.vmic || cableName()
  const items = HINTS.map((h) => `<details class="rows" style="padding:0 16px"><summary class="row" style="border:0;cursor:pointer;font-weight:500">${esc(h.name)}</summary>
    <div style="padding:0 0 14px;font-size:13.5px;line-height:1.5;display:flex;flex-direction:column;gap:6px">
    ${(h[getLang()] || h.ru).map((p) => `<span>${esc(p.replaceAll('{mic}', mic))}</span>`).join('')}</div></details>`).join('')
  return `
    <div class="bar"><div class="bar-title">${esc(t('hintsTitle'))}</div><div style="width:32px"></div></div>
    <div class="page"><div class="main" style="gap:10px">
      <p class="lead" style="margin:0 0 8px">${esc(t('hintsLead', { mic }))}</p>
      ${items}
      <label class="mac-only" style="display:flex;gap:10px;align-items:flex-start;margin-top:14px;font-size:13.5px;line-height:1.45">
        <input type="checkbox" data-change="fallback" ${st.settings.defaultMicFallback ? 'checked' : ''} style="margin-top:3px">
        <span>${esc(t('fallback'))}<br><span class="muted">${esc(t('fallbackHint'))}</span></span></label>
    </div></div>
    <div class="foot"><button class="btn" data-action="hintsback">${esc(t('back'))}</button><span></span></div>`
}

function micName(id) {
  if (!id) return t('systemDefault')
  const d = st.inputs.find((x) => x.ID === id)
  return d ? d.Name : id
}

function viewOnboarding() {
  const s = st.settings
  const stepCls = (n) => (st.step === n ? 'on' : '')
  let body = ''
  if (st.step === 1) {
    const ks = st.keyState
    body = `
      <div><h1>${esc(t('keyTitle'))}</h1><p class="lead">${esc(t('keyLead'))}</p></div>
      <div class="field"><span class="field-label">${esc(t('provider'))}</span><div class="row-value">Gemini Live Translate</div></div>
      <div class="field">
        <label for="key">${esc(t('apiKey'))} · <a data-action="getkey">${esc(t('getKey'))}</a></label>
        <div style="display:flex;gap:8px">
          <input class="input" id="key" type="password" autocomplete="off" spellcheck="false" data-input="key" value="${esc(st.keyInput)}" placeholder="AIza…">
          <button class="btn" data-action="checkkey" ${ks === 'checking' ? 'disabled' : ''}>${esc(ks === 'checking' ? t('checking') : t('check'))}</button>
        </div>
        ${ks === 'ok' ? `<span class="row-note ok">${ICON.check}${esc(t('keyOk'))}</span>` : ''}
        ${ks && ks !== 'ok' && ks !== 'checking' ? `<div class="note error">${ICON.warn}<span>${esc(errText(ks))}</span></div>` : ''}
        ${st.hasKey && !ks ? `<span class="muted" style="font-size:13px">${esc(t('keySaved'))}</span>` : ''}
      </div>`
  } else if (st.step === 2) {
    body = `
      <div><h1>${esc(t('soundTitle'))}</h1><p class="lead">${esc(t('soundLead'))}</p></div>
      ${vmicBlock()}
      <div class="fields">
        <div class="field">
          <label for="mic">${esc(t('yourMic'))}</label>
          <select class="select" id="mic" data-change="mic">
            <option value="">${esc(t('systemDefault'))}</option>
            ${st.inputs.map((d) => `<option value="${esc(d.ID)}" ${d.ID === s.micId ? 'selected' : ''}>${esc(d.Name)}</option>`).join('')}
          </select>
        </div>
        <div class="field">
          <label for="src">${esc(t('theirSound'))}</label>
          <select class="select" id="src" data-change="src">
            ${(st.sources.length ? st.sources : [{ ID: '', Name: '' }]).map((x) =>
              `<option value="${esc(x.ID)}" ${x.ID === s.sourceId ? 'selected' : ''}>${esc(sourceLabel(x))}</option>`).join('')}
          </select>
        </div>
      </div>
      ${st.sourcesErr ? `<div class="note error">${ICON.warn}<span>${esc(errText(st.sourcesErr))}</span></div>` : ''}
      <div class="note warn">${ICON.warn}<span>${esc(t('headphones'))}</span></div>
      <a data-action="hints" style="font-size:13.5px">${esc(t('hintsLink'))} →</a>`
  } else {
    body = `
      <div><h1>${esc(t('langTitle'))}</h1><p class="lead">${esc(t('langLead'))}</p></div>
      <div class="fields">
        <div class="field"><label for="mylang">${esc(t('myLang'))}</label>${langSelect('mylang', s.myLang)}</div>
        <div class="field"><label for="theirlang">${esc(t('theirLang'))}</label>${langSelect('theirlang', s.theirLang)}</div>
      </div>
      <div class="field"><span class="field-label">${esc(t('howToSpeak'))}</span>${modeSegment()}</div>
      <div class="field">
        <label for="voice">${esc(t('voice'))}</label>
        <select class="select" id="voice" data-change="voice">
          <option value="echo" ${s.voiceMode === 'echo' ? 'selected' : ''}>${esc(t('voiceEcho'))}</option>
          ${VOICES.map((v) => `<option value="${v}" ${s.voiceMode === 'preset' && s.voicePreset === v ? 'selected' : ''}>${esc(t('voicePreset', { name: v }))}</option>`).join('')}
        </select>
      </div>
      ${checkBlock()}`
  }
  const canNext = st.step !== 1 || st.hasKey
  return `
    <div class="bar"><div class="steps">
      <span class="${stepCls(1)}">1 ${esc(t('stepKey'))}</span><span class="sep"></span>
      <span class="${stepCls(2)}">2 ${esc(t('stepSound'))}</span><span class="sep"></span>
      <span class="${stepCls(3)}">3 ${esc(t('stepLang'))}</span>
    </div><div style="flex:1"></div></div>
    <div class="page"><div class="main">${body}</div></div>
    <div class="foot">
      <button class="btn" data-action="back" ${st.step === 1 && !st.hasKey ? 'disabled' : ''}>${esc(t('back'))}</button>
      <button class="btn btn-primary" data-action="next" ${canNext ? '' : 'disabled'}>${esc(st.step === 3 ? t('done') : t('next'))}</button>
    </div>`
}

// Voice check: your speech, translated with the settings on screen, into your headphones.
function checkBlock() {
  const l = st.checkLine
  let body = ''
  if (st.checking) {
    const live = st.meStatus === 'live'
    body = `<div style="display:flex;align-items:center;gap:12px">
        <div class="meter" id="check-meter"><div style="width:${Math.min(100, st.level.me * 400)}%"></div></div>
        <span class="muted" style="font-size:13px">${esc(live ? t('checkSpeak') : t('checkConnecting'))}</span></div>
      ${l ? `<div class="check-line"><span>${esc(l.original)}</span><b>${esc(l.translated)}</b></div>` : ''}`
  }
  const err = st.checkErr || (st.checking && st.meStatus === 'error' ? st.meErr : '')
  return `<div class="field check">
      <div style="display:flex;align-items:center;gap:12px">
        <button class="btn" data-action="check" ${st.hasKey ? '' : 'disabled'}>${ICON.mic}${esc(st.checking ? t('checkStop') : t('checkVoice'))}</button>
      </div>
      ${body}
      ${err ? `<div class="note error">${ICON.warn}<span>${esc(err === 'mic_is_cable' ? warnText(err) : errText(err))}</span></div>` : ''}
      ${st.checkEnded && !st.checking ? `<span class="muted" style="font-size:13px">${esc(t('checkEnded'))}</span>` : ''}
      <div class="note warn">${ICON.warn}<span>${esc(t('checkPaid'))}</span></div>
    </div>`
}

async function endCheck() {
  if (!st.checking) return
  st.checking = false
  await Go.StopCheck()
}

function viewHome() {
  const s = st.settings
  const row = (label, value, extra = '') => `<div class="row"><span class="row-label">${esc(label)}</span><span class="row-value">${value}</span>${extra}</div>`
  const change = (step) => `<a data-action="edit" data-step="${step}">${esc(t('change'))}</a>`
  return `
    <div class="bar"><div class="bar-title">${esc(t('appTitle'))}</div>
      <button class="icon-btn" aria-label="${esc(t('settings'))}" data-action="edit" data-step="1">${ICON.gear}</button></div>
    <div class="page">
      <div class="main">
        <div><h1>${esc(st.hasKey ? t('ready') : t('notReady'))}</h1><p class="lead">${esc(st.hasKey ? t('readyLead') : t('notReadyLead'))}</p></div>
        <div class="rows">
          ${row(t('provider'), 'Gemini Live Translate', st.hasKey ? `<span class="row-note ok">${ICON.check}${esc(t('keyOk'))}</span>` : change(1))}
          ${row(t('languages'), `${esc(langName(s.myLang))} ⇄ ${esc(langName(s.theirLang))}`, change(3))}
          ${row(t('yourMic'), esc(micName(s.micId)), change(2))}
          ${row(t('theirSound'), esc(sourceName(s.sourceId)), change(2))}
          ${row(t('toCall'), st.vmic ? `${esc(st.vmic)}<small>${esc(t('pickInCall'))} · <a data-action="hints">${esc(t('hintsLink'))}</a></small>` : esc(t('vmicMissing')),
            st.vmic ? `<span class="row-note ok">${ICON.check}${esc(t('found'))}</span>` : change(2))}
        </div>
        <div class="field"><span class="field-label">${esc(t('howToSpeak'))}</span>${modeSegment()}</div>
        ${checkBlock()}
        ${st.preflight.map((w) => `<div class="note warn">${ICON.warn}<span>${esc(warnText(w))}</span></div>`).join('')}
        ${st.startErr ? `<div class="note error">${ICON.warn}<span>${esc(errText(st.startErr))}</span></div>` : ''}
        <div style="flex:1"></div>
        <div style="display:flex;align-items:center;gap:16px">
          <button class="btn btn-primary btn-big" data-action="start" ${st.hasKey && !st.starting ? '' : 'disabled'}>${ICON.play}${esc(st.starting ? t('starting') : t('start'))}</button>
        </div>
      </div>
      <aside class="side"><span class="side-title">${esc(t('recent'))}</span>
        ${st.calls.length ? st.calls.map((c) => `<button class="call-item" data-action="opencall" data-id="${esc(c.id)}">
          <b>${esc(c.title)}</b><span>${esc(callMeta(c))}</span></button>`).join('') : `<span class="side-empty">${esc(t('noCalls'))}</span>`}</aside>
    </div>`
}

function callMeta(c, withLines) {
  const d = new Date(c.startedAt)
  const parts = [d.toLocaleDateString(getLang(), { day: 'numeric', month: 'long' }) + ', ' + d.toLocaleTimeString(getLang(), { hour: '2-digit', minute: '2-digit' })]
  parts.push(c.endedAt ? t('min', { n: Math.max(1, Math.round((new Date(c.endedAt) - d) / 60000)) }) : t('unfinished'))
  if (withLines) parts.push(t('lines', { n: c.lines.length }))
  return parts.join(' · ')
}

function reviewView(c) {
  const r = c.review
  if (!r) {
    if (st.reviewing[c.id]) return `<div class="col"><p class="muted">${esc(t('reviewing'))}</p></div>`
    const err = st.reviewErr[c.id]
    return `<div class="col">${err ? `<div class="note error">${ICON.warn}<span>${esc(t('err.review', { err: errText(err) }))}</span></div>` : `<p class="muted">${esc(t('noReview'))}</p>`}
      ${c.lines.length ? `<div><button class="btn btn-primary" data-action="review">${esc(t('makeReview'))}</button></div>` : ''}</div>`
  }
  return `<div class="col">
      <section><h2>${esc(t('short'))}</h2><p>${esc(r.summary)}</p></section>
      ${r.weak.length ? `<section><h2>${esc(t('weakTitle'))}</h2>${r.weak.map((w) => `<div class="weak"><b>«${esc(w.question)}»</b>
        <span class="why">${esc(w.why)}</span><span><em>${esc(t('better'))}</em> ${esc(w.better)}</span></div>`).join('')}</section>` : ''}
    </div>
    <div class="col narrow">
      <section><h2>${esc(t('agreements'))}</h2>${r.agreements.length
        ? `<ul class="dots">${r.agreements.map((a) => `<li>${esc(a)}</li>`).join('')}</ul>` : `<p class="muted" style="font-size:13.5px">${esc(t('noAgreements'))}</p>`}</section>
      ${r.questions.length ? `<section><h2>${esc(t('questions', { n: r.questions.length }))}</h2>${r.questions.map((q) =>
        `<div class="qa"><b style="font-weight:500">${esc(q.question)}</b>${q.questionTranslated ? `<span>${esc(q.questionTranslated)}</span>` : ''}</div>`).join('')}</section>` : ''}
    </div>`
}

function transcriptView(c) {
  return `<div class="col">${c.lines.map((l) => `<div class="turn ${l.speaker === 'me' ? 'me' : ''}">
      <small>${esc(t(l.speaker === 'me' ? 'me' : 'them').toUpperCase())}</small>${esc(l.original)}${l.translated ? `<span>${esc(l.translated)}</span>` : ''}</div>`).join('')}</div>`
}

function viewCall() {
  const c = st.call
  return `
    <div class="bar"><a data-action="home" style="font-size:13px;color:var(--muted)">${esc(t('history'))}</a><div class="bar-title"></div><div style="width:32px"></div></div>
    <div class="call-head"><div>
        <input class="call-title" data-change="rename" value="${esc(c.title)}" aria-label="title">
        <span class="call-meta">${esc(callMeta(c, true))} · ${esc(langName(st.settings.myLang))} ⇄ ${esc(langName(st.settings.theirLang))}</span></div>
      <button class="btn" data-action="exportmd">${esc(t('exportMd'))}</button>
      <button class="btn btn-primary" data-action="copyai">${esc(st.notice === 'copied' ? t('copied') : t('copyAI'))}</button>
      <button class="btn" data-action="delcall" style="${st.delSure ? 'color:var(--err)' : ''}">${esc(st.delSure ? t('delSure') : t('del'))}</button>
    </div>
    ${st.notice && st.notice !== 'copied' ? `<div style="padding:8px 32px 0;font-size:12.5px;color:var(--muted)">${esc(st.notice)}</div>` : ''}
    <div class="tabs" role="tablist">
      <button role="tab" aria-selected="${st.tab === 'review'}" data-action="tab" data-value="review">${esc(t('tabReview'))}</button>
      <button role="tab" aria-selected="${st.tab === 'transcript'}" data-action="tab" data-value="transcript">${esc(t('tabTranscript'))}</button>
    </div>
    <div class="call-body">${st.tab === 'review' ? reviewView(c) : transcriptView(c)}</div>`
}

async function openCall(id) {
  const [c, err] = await Go.GetCall(id).then((c) => [c, null], (e) => [null, e])
  if (err) return
  Object.assign(st, { call: c, view: 'call', tab: 'review', delSure: false, notice: '' })
  render()
}

async function loadCalls() { st.calls = (await Go.ListCalls()) || [] }

function statusView() {
  const map = {
    live: ['', t('live')], connecting: ['warn', t('connecting')], reconnecting: ['warn', t('reconnecting')],
    offline: ['warn', t('offline')], error: ['off', t('error')], stopped: ['off', t('stopped')],
  }
  return map[st.status] || map.connecting
}

function elapsed() {
  if (!st.startedAt) return '0:00'
  const sec = Math.floor((Date.now() - st.startedAt) / 1000)
  const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60), s = sec % 60
  const pad = (n) => String(n).padStart(2, '0')
  return h ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`
}

function lineView(l, age) {
  const old = age >= 4 ? ' old' : ''
  const partial = l.final ? '' : ' partial'
  const primary = l.translated || l.original
  const secondary = l.translated ? l.original : ''
  if (l.speaker === 'me') {
    const tag = st.settings.speechMode === 'prompter' ? t('tagRead') : (l.final ? t('tagSent') : t('tagSending'))
    const big = st.settings.speechMode === 'prompter' ? ' style="font-size:18px;font-weight:600"' : ''
    return `<div class="msg me${old}${partial}"><div class="msg-who"><span>${esc(t('me'))}</span><span>· ${esc(tag)}</span></div>
      <div class="msg-primary"${big}>${esc(primary)}</div><div class="msg-secondary">${esc(secondary)}</div></div>`
  }
  return `<div class="msg${old}${partial}"><div class="msg-who"><span>${esc(t('them'))}</span></div>
    <div class="msg-primary">${esc(primary)}</div><div class="msg-secondary">${esc(secondary)}</div></div>`
}

function speaking() {
  const m = st.settings.speechMode
  if (m === 'prompter' || st.meStatus === 'error') return false
  return (m === 'always' || st.ptt) && st.level.me > 0.02
}

function voiceSelect() {
  const s = st.settings
  return `<select class="select" style="height:32px;width:auto;font-size:12.5px;padding:0 6px" aria-label="${esc(t('voice'))}" data-change="livevoice">
    <option value="echo" ${s.voiceMode === 'echo' ? 'selected' : ''}>${esc(t('voiceEcho'))}</option>
    ${VOICES.map((v) => `<option value="${v}" ${s.voiceMode === 'preset' && s.voicePreset === v ? 'selected' : ''}>${esc(v)}</option>`).join('')}
  </select>`
}

function modeHint() {
  if (speaking()) {
    return `<div class="mode-hint" style="height:32px;padding:0 12px 0 10px;border-radius:16px;background:var(--accent);color:var(--on-accent);font-weight:600">${ICON.mic}<span>${esc(t('toCallLang', { lang: st.settings.theirLang.toUpperCase() }))}</span></div>`
  }
  const m = st.settings.speechMode
  if (m === 'hotkey') return `<div class="mode-hint">${ICON.mic}<span>${esc(t('hintHold'))}</span><span class="kbd">${esc(hotkeyLabel(st.settings.hotkey))}</span><span>${esc(t('hintSpeak'))}</span></div>`
  if (m === 'prompter') return `<div class="mode-hint">${ICON.eye}<span>${esc(t('hintPrompter'))}</span></div>`
  return `<div class="mode-hint"><span class="dot" style="background:var(--accent);box-shadow:none"></span><span>${esc(t('hintAlways'))}</span></div>`
}

function viewLive() {
  const [dotCls, label] = statusView()
  const s = st.settings
  const shown = st.lines.slice(-40)
  let banner = ''
  if (st.status === 'reconnecting') banner = `<div class="banner">${ICON.refresh}<span>${esc(t('bannerReconnecting'))}</span></div>`
  else if (st.status === 'offline') banner = `<div class="banner">${ICON.refresh}<span>${esc(t('bannerOffline'))}</span></div>`
  else if (st.status === 'error') banner = `<div class="banner error">${ICON.warn}<span>${esc(errText(st.statusErr))}</span></div>`
  if (st.meStatus === 'error') banner += `<div class="banner error">${ICON.warn}<span>${esc(t('meStopped', { err: errText(st.meErr) }))}</span></div>`
  for (const w of st.warnings) {
    const btn = w === 'hotkey' && document.body.dataset.os === 'darwin' ? ` <a data-action="keyaccess">${esc(t('openSettings'))}</a>` : ''
    banner += `<div class="banner">${ICON.warn}<span>${esc(warnText(w))}${btn}</span></div>`
  }
  return `
    <div class="bar" style="gap:10px;padding-right:6px">
      <span class="dot ${dotCls}"></span><span class="status-label">${esc(label)}</span>
      <span class="muted" style="font-size:12px" id="timer">${elapsed()}</span>
      <span class="chip">${esc(s.myLang.toUpperCase())} ⇄ ${esc(s.theirLang.toUpperCase())}</span>
      <div style="flex:1"></div>
      <button class="icon-btn" aria-label="${esc(t('opacity'))}" data-action="opacity">${ICON.drop}</button>
      <button class="icon-btn" aria-label="${esc(t('pin'))}" aria-pressed="${st.pinned}" data-action="pin">${ICON.pin}</button>
      <button class="icon-btn" aria-label="${esc(t('collapse'))}" data-action="strip">${ICON.collapse}</button>
    </div>
    ${banner}
    <div class="feed-wrap">
      ${shown.length ? `<div class="feed">${shown.map((l, i) => lineView(l, shown.length - 1 - i)).join('')}</div><div class="feed-fade"></div>`
        : `<div class="feed-empty">${esc(t('feedEmpty')).replace('\n', '<br>')}</div>`}
    </div>
    <div class="live-foot"><button class="icon-btn" style="width:auto;padding:0 4px;height:36px" data-action="cyclemode" aria-label="${esc(t('howToSpeak'))}">${modeHint()}</button><div style="flex:1"></div>
      ${voiceSelect()}
      <button class="btn" data-action="stop" ${st.stopping ? 'disabled' : ''}><span class="stop-sq"></span>${esc(t('stop'))}</button></div>`
}

function viewStrip() {
  const [dotCls] = statusView()
  const last = [...st.lines].reverse().find((l) => l.speaker === 'them')
  return `<div class="strip">
    <span class="dot ${dotCls}"></span>
    <div class="strip-text">
      <div class="strip-primary"><b>${esc(t('them').toUpperCase())}</b>${esc(last ? last.translated || last.original : '…')}</div>
      <div class="strip-secondary">${esc(last && last.translated ? last.original : '')}</div>
    </div>
    ${st.settings.speechMode === 'hotkey' ? `<span class="kbd">${esc(hotkeyLabel(st.settings.hotkey))}</span>` : ''}
    <button class="icon-btn" aria-label="${esc(t('expand'))}" data-action="strip">${ICON.expand}</button>
  </div>`
}

// ---------- actions ----------

async function save() {
  await Go.SaveSettings(st.settings)
}

async function loadDevices() {
  const [inputs, sources, sourcesErr, vmic, preflight] = await Promise.all([
    Go.ListInputs(), Go.ListSources(), Go.SourcesError(), Go.VirtualMicName(), Go.Preflight()])
  Object.assign(st, { inputs, sources, sourcesErr, vmic, preflight })
}

const cableName = () => (document.body.dataset.os === 'windows' ? 'VB-Cable' : 'BlackHole')

function warnText(code) {
  return t('warn.' + code, { name: st.vmic || cableName() })
}

function vmicBlock() {
  if (st.vmic) {
    return `<div class="rows"><div class="row"><span class="row-note ok" style="font-size:14px">${ICON.check}</span>
      <span class="row-value">${esc(t('vmicTitle', { name: st.vmic }))}<small>${esc(t('vmicFound'))}</small></span></div>
      <div class="row"><span class="row-value" style="font-weight:400;font-size:13px">${esc(t('pickMic', { name: st.vmic }))}</span></div></div>`
  }
  return `<div class="note warn" style="flex-direction:column;gap:10px"><div style="display:flex;gap:10px">${ICON.warn}
      <span><b>${esc(t('vmicMissing'))}</b><br>${esc(t('vmicMissingLead'))}</span></div>
      <div style="display:flex;gap:8px"><button class="btn btn-primary" data-action="installvmic">${esc(t('install', { name: cableName() }))}</button>
      <button class="btn" data-action="recheck">${esc(t('recheck'))}</button></div></div>`
}

const actions = {
  async hints() { st.hintsFrom = st.view; st.view = 'hints'; render() },
  async hintsback() { st.view = st.hintsFrom || 'home'; render() },
  async installvmic() { await Go.InstallVirtualMic() },
  async recheck() { await loadDevices(); render() },
  async getkey() { BrowserOpenURL('https://aistudio.google.com/apikey') },
  async keyaccess() { await Go.OpenKeyAccess() },
  async checkkey() {
    const key = st.keyInput.trim()
    if (!key) { st.keyState = 'empty'; return render() }
    st.keyState = 'checking'; render()
    const err = await Go.APIKeyError(st.settings.provider, key)
    st.keyState = err || 'ok'
    if (!err) { st.hasKey = true; st.keyInput = '' }
    render()
  },
  async check() {
    if (st.checking) { await endCheck(); render(); return }
    Object.assign(st, { checkErr: '', checkLine: null, checkEnded: false, meStatus: 'connecting', meErr: '' })
    st.checking = true; render()
    const err = await Go.CheckError(st.settings)
    if (err) { st.checking = false; st.checkErr = err }
    render()
  },
  async back() {
    await endCheck()
    if (st.step > 1) st.step--
    else st.view = 'home'
    render()
  },
  async next() {
    await endCheck()
    if (st.step === 2 || st.step === 3) await save()
    if (st.step < 3) {
      st.step++
      if (st.step === 2) await loadDevices()
    } else {
      st.view = 'home'
    }
    render()
  },
  async edit(el) {
    await endCheck()
    st.step = Number(el.dataset.step) || 1
    st.keyState = ''
    if (st.step === 2) await loadDevices()
    st.view = 'onboarding'
    render()
  },
  async mode(el) {
    st.settings.speechMode = el.dataset.value
    await Go.SetMode(st.settings.speechMode)
    render()
  },
  async cyclemode() {
    const order = ['always', 'hotkey', 'prompter']
    st.settings.speechMode = order[(order.indexOf(st.settings.speechMode) + 1) % order.length]
    st.warnings = st.warnings.filter((w) => w !== 'hotkey')
    await Go.SetMode(st.settings.speechMode)
    render()
  },
  async start() {
    st.checking = false // the backend ends the check itself
    st.starting = true; st.startErr = ''; render()
    st.lines = []; st.status = 'connecting'; st.statusErr = ''
    st.meStatus = ''; st.meErr = ''; st.ptt = false; st.warnings = []
    const err = await Go.StartError()
    st.starting = false
    if (err) { st.startErr = err; return render() }
    st.startedAt = Date.now()
    st.view = 'live'; st.strip = false; st.pinned = true
    WindowSetSize(380, 560)
    WindowSetAlwaysOnTop(true)
    render()
  },
  async stop() {
    if (st.stopping) return
    st.stopping = true
    const id = await Go.Stop().catch(() => '')
    st.stopping = false
    st.view = 'home'; st.startedAt = 0; st.alpha = 1; st.lines = []; st.warnings = []
    document.documentElement.style.setProperty('--alpha', 1)
    WindowSetAlwaysOnTop(false)
    WindowSetSize(960, 640)
    await loadCalls()
    if (id) { st.reviewing[id] = true; return openCall(id) }
    render()
  },
  async opencall(el) { await openCall(el.dataset.id) },
  async home() { await loadCalls(); st.view = 'home'; render() },
  async tab(el) { st.tab = el.dataset.value; render() },
  async review() {
    const id = st.call.id
    const err = await Go.RunReview(id).then(() => '', (e) => String(e))
    if (err) st.reviewErr[id] = err
    else { st.reviewing[id] = true; delete st.reviewErr[id] }
    render()
  },
  async exportmd() {
    const path = await Go.ExportMarkdown(st.call.id).catch(() => '')
    st.notice = path ? t('saved', { path }) : ''
    render()
  },
  async copyai() {
    await Go.CopyForAI(st.call.id)
    st.notice = 'copied'; render()
    setTimeout(() => { if (st.notice === 'copied') { st.notice = ''; render() } }, 2000)
  },
  async delcall() {
    if (!st.delSure) { st.delSure = true; return render() }
    await Go.DeleteCall(st.call.id)
    await actions.home()
  },
  async opacity() {
    const steps = [1, 0.85, 0.7, 0.55]
    st.alpha = steps[(steps.indexOf(st.alpha) + 1) % steps.length]
    document.documentElement.style.setProperty('--alpha', st.alpha)
  },
  async pin() {
    st.pinned = !st.pinned
    WindowSetAlwaysOnTop(st.pinned)
    render()
  },
  async strip() {
    st.strip = !st.strip
    if (st.strip) WindowSetSize(560, 64)
    else WindowSetSize(380, 560)
    render()
  },
}

const changes = {
  async rename(v) {
    if (!v.trim()) return render()
    await Go.RenameCall(st.call.id, v)
    st.call.title = v.trim()
  },
  async fallback(_, el) {
    st.settings.defaultMicFallback = el.checked
    await save()
  },
  async livevoice(v) {
    changes.voice(v)
    await Go.SetVoice(st.settings.voiceMode, st.settings.voicePreset)
  },
  mic(v) { st.settings.micId = v },
  src(v) { st.settings.sourceId = v },
  mylang(v) { st.settings.myLang = v },
  theirlang(v) { st.settings.theirLang = v },
  voice(v) {
    if (v === 'echo') st.settings.voiceMode = 'echo'
    else Object.assign(st.settings, { voiceMode: 'preset', voicePreset: v })
    if (st.checking) { st.checking = false; actions.check() } // hear the new voice
  },
}

root.addEventListener('click', (e) => {
  const el = e.target.closest('[data-action]')
  if (!el || el.disabled) return
  e.preventDefault()
  actions[el.dataset.action]?.(el)
})
root.addEventListener('change', (e) => {
  const el = e.target.closest('[data-change]')
  if (el) changes[el.dataset.change]?.(el.value, el)
})
root.addEventListener('input', (e) => {
  if (e.target.dataset.input === 'key') { st.keyInput = e.target.value; if (st.keyState && st.keyState !== 'checking') st.keyState = '' }
})
root.addEventListener('keydown', (e) => {
  if (e.key === 'Enter' && e.target.dataset.input === 'key') actions.checkkey()
})

// ---------- backend events ----------

EventsOn('line', (l) => {
  if (st.checking) { st.checkLine = l; render(); return }
  const i = st.lines.findIndex((x) => x.id === l.id)
  if (i >= 0) st.lines[i] = l
  else st.lines.push(l)
  if (st.view === 'live') render()
})
EventsOn('status', (p) => {
  if (p.speaker === 'me') { st.meStatus = p.status; st.meErr = p.error || '' }
  if (st.checking) { render(); return }
  else { st.status = p.status; st.statusErr = p.error || '' }
  if (st.view === 'live') render()
})
EventsOn('level', (p) => {
  const was = speaking()
  st.level = p
  const m = document.querySelector('#check-meter > div')
  if (m) m.style.width = `${Math.min(100, p.me * 400)}%`
  if (st.view === 'live' && !st.strip && was !== speaking()) render()
})
EventsOn('check', () => { st.checking = false; st.checkEnded = true; render() })
EventsOn('ptt', (down) => { st.ptt = down; if (st.view === 'live') render() })
EventsOn('review', async (p) => {
  delete st.reviewing[p.callId]
  if (p.error) st.reviewErr[p.callId] = p.error
  if (st.view === 'call' && st.call?.id === p.callId) await openCall(p.callId)
})
EventsOn('warning', (p) => {
  if (p.code === 'hotkey_ok') st.warnings = st.warnings.filter((w) => w !== 'hotkey')
  else if (!st.warnings.includes(p.code)) st.warnings.push(p.code)
  if (st.view === 'live') render()
})

window.addEventListener('focus', async () => {
  if (st.view === 'home' || (st.view === 'onboarding' && st.step === 2)) { await loadDevices(); render() }
})

setInterval(() => {
  const el = document.getElementById('timer')
  if (el) el.textContent = elapsed()
}, 1000)

// ---------- boot ----------

async function boot() {
  Environment().then((env) => { document.body.dataset.os = env.platform })
  st.settings = await Go.GetSettings()
  setLang(st.settings.uiLang)
  document.documentElement.lang = st.settings.uiLang
  st.hasKey = await Go.HasAPIKey(st.settings.provider)
  await Promise.all([loadDevices(), loadCalls()])
  st.view = st.hasKey ? 'home' : 'onboarding'
  st.step = 1
  render()
}

// Dev only: lets the UI be inspected without a key or a call.
if (import.meta.env.DEV) Object.assign(window, { __st: st, __render: render })

boot()
