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
  button.onclick = async () => {
    try { await navigator.clipboard.writeText(box.querySelector('code').textContent); button.textContent = zh ? '已複製' : 'Copied'; }
    catch { button.textContent = zh ? '請選取指令複製' : 'Select text to copy'; }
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
      select('release').textContent = tag + (zh ? ' 發行說明與下載' : ' release notes and downloads');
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
