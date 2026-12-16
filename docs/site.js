'use strict';
const repo = 'https://github.com/clonn/muse-ai-cli';
const zh = document.documentElement.lang === 'zh-Hant';
const select = (id) => document.getElementById(id);
const controls = document.querySelector('.platforms');
controls.hidden = false;
function platform(id) {
  for (const button of controls.querySelectorAll('button')) {
    const active = button.dataset.platform === id;
    button.setAttribute('aria-pressed', String(active));
    select(button.dataset.platform).hidden = !active;
  }
}
controls.addEventListener('click', e => { if (e.target.dataset.platform) platform(e.target.dataset.platform); });
platform(navigator.userAgent.includes('Windows') ? 'win' : 'mac');
for (const box of document.querySelectorAll('.command')) {
  if (!navigator.clipboard) break;
  const button = document.createElement('button');
  button.textContent = zh ? '複製' : 'Copy';
  let reset;
  button.setAttribute("aria-live", "polite");
  button.onclick = async () => {
    clearTimeout(reset);
    try { await navigator.clipboard.writeText(box.querySelector('code').textContent); button.textContent = zh ? '已複製' : 'Copied'; }
    catch { button.textContent = zh ? '請選取指令複製' : 'Select text to copy'; }
    reset = setTimeout(() => { button.textContent = zh ? '複製' : 'Copy'; }, 2200);
  };
  box.append(button);
}
async function release() {
  for (const url of ['https://api.github.com/repos/clonn/muse-ai-cli/releases/latest','release.json']) {
    try {
      const response = await fetch(url, {signal: AbortSignal.timeout(4500)});
      if (!response.ok) continue;
      const {tag_name: tag, assets} = await response.json();
      if (!/^v\d+\.\d+\.\d+$/.test(tag) || !Array.isArray(assets)) continue;
      select('release').textContent = tag + (zh ? ' · 更新紀錄 ↗' : ' · Release notes ↗');
      select('release').href = repo + '/releases/tag/' + tag;
      select('manual').href = repo + '/blob/' + tag + (zh ? '/README.zh-Hant.md' : '/README.md');
      const available = assets.some(a => a.name === 'install.ps1');
      select('win-state').hidden = available;
      select('win-command').hidden = !available;
      if (!available) select('win-state').firstChild.textContent = zh ? tag + ' 僅提供 macOS 安裝檔。 ' : tag + ' provides a macOS download only. ';
      return;
    } catch { /* Try the release bundled with the site. */ }
  }
}
release();

const motion = matchMedia('(prefers-reduced-motion: no-preference)');
const choices = document.querySelector('.choices');
const replay = select('replay');
const answer = select('answer');
let timer;
function play(button) {
  clearInterval(timer);
  for (const option of choices.children) option.setAttribute('aria-pressed', String(option === button));
  const {cmd, question, reply, note} = button.dataset;
  select('cmd').textContent = cmd;
  select('question').textContent = question;
  select('note').textContent = note;
  if (!motion.matches) {
    answer.textContent = reply;
    return;
  }
  answer.textContent = '';
  const letters = Array.from(reply);
  timer = setInterval(() => {
    answer.textContent += letters.shift();
    if (!letters.length) clearInterval(timer);
  }, 18);
}
choices.hidden = replay.hidden = false;
for (const option of choices.children) option.onclick = () => play(option);
replay.onclick = () => play(choices.querySelector('[aria-pressed=true]'));

const art = document.querySelector('.art');
art.addEventListener('pointermove', event => {
  if (!motion.matches || event.pointerType !== 'mouse') return;
  const box = art.getBoundingClientRect();
  art.style.setProperty('--rx', (0.5 - (event.clientY - box.top) / box.height) * 8 + 'deg');
  art.style.setProperty('--ry', ((event.clientX - box.left) / box.width - 0.5) * 9 + 'deg');
});
art.addEventListener('pointerleave', () => {
  art.style.removeProperty('--rx');
  art.style.removeProperty('--ry');
});
