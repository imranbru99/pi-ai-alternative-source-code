(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  $$('[data-toggle]').forEach(b => b.onclick = () => document.getElementById(b.dataset.toggle).classList.toggle('open'));
  $$('[data-submit]').forEach(s => s.onchange = () => s.form.submit());
  $$('[data-print]').forEach(b => b.onclick = () => print());
  const sent = new WeakMap();
  document.addEventListener('submit', e => {
    const b = e.submitter, f = e.target; if (b && b.dataset.confirm && !confirm(b.dataset.confirm)) return e.preventDefault();
    if (e.defaultPrevented || f.getAttribute('method') !== 'post') return;
    const what = [b?.getAttribute('formaction') || f.getAttribute('action'), ...[...new FormData(f)].map(([k, v]) => k + '=' + (v.name ?? v)), b?.name, b?.value].join('\n');
    if (sent.get(f) === what) return e.preventDefault(); // a double click sends the same form only once
    setTimeout(() => { if (!e.defaultPrevented) { sent.set(f, what); setTimeout(() => sent.delete(f), 10000); } });
  });
  const links = $$('aside nav a').filter(a => location.pathname === a.pathname || (!['/app', '/admin'].includes(a.pathname) && location.pathname.startsWith(a.pathname + '/')));
  if (links.length) links.at(-1).classList.add('on');
  if (document.body.classList.contains('app')) {
    const es = new EventSource('/app/live'); window.live = es;
    addEventListener('pagehide', () => es.close()); addEventListener('pageshow', e => { if (e.persisted) location.reload(); });
    es.addEventListener('notification', e => {
      const d = JSON.parse(e.data), u = $('#unread'); u.hidden = false; u.textContent = +(u.textContent || 0) + 1;
      const t = document.createElement('a'); t.className = 'toast'; t.textContent = d.title; t.href = d.href || '/app/notifications'; document.body.append(t); setTimeout(() => t.remove(), 6000);
    });
  }
})();
(() => {
  const form = document.getElementById('say'), talk = document.getElementById('talk'); if (!form || !talk) return;
  const $ = id => document.getElementById(id), log = $('log'), box = form.elements.text, mic = $('mic'), aloud = $('aloud'), hear = $('hear'), offer = $('offer');
  const end = () => { log.scrollTop = log.scrollHeight; }, el = (c, t) => { const e = document.createElement('div'); e.className = c; e.textContent = t; log.append(e); end(); return e; }; if (talk.dataset.chat) end();
  aloud.checked = localStorage.getItem('aloud') === 'true'; aloud.onchange = () => { localStorage.setItem('aloud', aloud.checked); if (!aloud.checked) window.speechSynthesis?.cancel(); };
  const speak = t => { if (!aloud.checked || !window.speechSynthesis) return; speechSynthesis.cancel(); speechSynthesis.speak(new SpeechSynthesisUtterance(t)); };
  const fit = () => { box.style.height = 'auto'; box.style.height = box.scrollHeight + 'px'; }; box.addEventListener('input', fit);
  box.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); form.requestSubmit(); } });
  const cards = hs => { const d = document.createElement('div'); d.className = 'help-cards'; for (const h of hs.length ? hs : [{ name: 'Local emergency number', contact: '', region: '' }]) { const c = document.createElement('div'); for (const [t, cl, v] of [['b', '', h.name], ['span', 'tel', h.contact], ['small', '', [h.region, h.hours].filter(Boolean).join(', ')]]) { if (!v) continue; const x = document.createElement(t); x.className = cl; x.textContent = v; c.append(x); } if (/^https?:/.test(h.url || '')) { const a = document.createElement('a'); a.href = h.url; a.target = '_blank'; a.rel = 'noopener noreferrer'; a.textContent = 'Website'; c.append(a); } d.append(c); } log.append(d); end(); };
  let busy = null;
  const send = async () => {
    const text = box.value.trim(); if (!text || busy) return; box.value = ''; fit(); offer.hidden = true; window.speechSynthesis?.cancel(); $('hello')?.remove();
    el('ln you', text); const out = el('ln candle wait', ''); busy = new AbortController(); let got = '';
    const body = new URLSearchParams({ text, chat: talk.dataset.chat, style: form.elements.style?.value || '' });
    const on = { chat: d => { if (!talk.dataset.chat) { talk.dataset.chat = d.id; history.replaceState(null, '', '/app?chat=' + d.id); } }, text: t => { got += t; out.textContent = got; end(); }, problem: t => { out.className = 'ln problem'; out.textContent = t; if (!got) box.value = text; }, done: d => { if (d.kind) out.classList.add(d.kind); out.textContent = d.reply; end(); if (d.helplines) cards(d.helplines); if (d.remember) { $('offertext').textContent = d.remember; offer.hidden = false; } const p = document.querySelector('.chathead progress'); if (p && d.kind === 'exercise') p.value++; speak(d.reply); } };
    try {
      const r = await fetch('/app/talk', { method: 'POST', headers: { accept: 'text/event-stream' }, body, signal: busy.signal }); if (r.redirected) { location.reload(); return; }
      const rd = r.body.pipeThrough(new TextDecoderStream()).getReader(); let buf = '';
      for (;;) { const { done, value } = await rd.read(); if (done) break; buf += value; let i; while ((i = buf.indexOf('\n\n')) >= 0) { const [a, b] = buf.slice(0, i).split('\ndata: '); buf = buf.slice(i + 2); on[a.replace('event: ', '')]?.(JSON.parse(b)); } }
    } catch { on.problem('The connection was lost. Your message may not have arrived.'); }
    out.classList.remove('wait'); busy = null; box.focus();
  };
  form.addEventListener('submit', e => { e.preventDefault(); send(); });
  $('skip').onclick = () => { offer.hidden = true; }; $('keep').onclick = async () => { const r = await fetch('/app/memory', { method: 'POST', body: new URLSearchParams({ text: $('offertext').textContent }) }); offer.hidden = r.ok; };
  const Rec = window.SpeechRecognition || window.webkitSpeechRecognition; if (!Rec) { mic.disabled = true; mic.title = 'This browser has no speech recognition'; return; }
  let rec = null; mic.onclick = () => { if (rec) { rec.stop(); return; } window.speechSynthesis?.cancel(); rec = new Rec(); rec.lang = navigator.language; rec.interimResults = true; rec.onresult = e => { const x = e.results[e.results.length - 1]; box.value = x[0].transcript; fit(); if (x.isFinal) send(); }; rec.onerror = e => { hear.textContent = e.error === 'not-allowed' ? 'The microphone is blocked in this browser.' : ''; }; rec.onend = () => { rec = null; mic.classList.remove('on'); if (hear.textContent === 'Listening') hear.textContent = ''; }; mic.classList.add('on'); hear.textContent = 'Listening'; rec.start(); };
})();
