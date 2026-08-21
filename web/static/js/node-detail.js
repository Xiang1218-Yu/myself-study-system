// node-detail.js - 节点详情页：节点信息展示与学习日志增改。单一职责。
(function () {
  if (!App.requireAuth()) return;
  const TREE_ID = window.TREE_ID;
  const NODE_ID = window.NODE_ID;

  document.getElementById('back-to-tree').href = `/trees/${TREE_ID}`;

  const modal = document.getElementById('log-modal');
  const form = document.getElementById('log-form');
  document.getElementById('add-log-btn').onclick = () => { form.reset(); modal.classList.remove('hidden'); };
  document.getElementById('cancel-log').onclick = () => modal.classList.add('hidden');

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const body = {
      hours: parseFloat(fd.get('hours') || '0'),
      content: fd.get('content') || '',
    };
    try {
      await App.API.post(`/api/v1/nodes/${NODE_ID}/logs`, body);
      modal.classList.add('hidden');
      App.toast('记录已保存');
      load();
    } catch (err) {
      const el = document.getElementById('log-form-error');
      el.textContent = err.message; el.classList.remove('hidden');
    }
  });

  async function load() {
    try {
      const node = await App.API.get(`/api/v1/nodes/${NODE_ID}`);
      renderNode(node.node);
      renderLogs(node.logs || []);
    } catch (e) {
      document.getElementById('node-detail').innerHTML =
        `<p class="text-red-500">${App.escapeHtml(e.message)}</p>`;
    }
  }

  function renderNode(n) {
    const status = {
      not_started:'未开始', learning:'学习中', mastered:'已掌握', expert:'已精通'
    }[n.status] || n.status;
    document.getElementById('node-detail').innerHTML = `
      <div class="flex items-center gap-3 mb-3">
        <h1 class="text-xl font-bold">${App.escapeHtml(n.name)}</h1>
        <span class="text-sm bg-slate-100 px-2 py-0.5 rounded">${status}</span>
      </div>
      ${n.description ? `<p class="text-slate-600 mb-3">${App.escapeHtml(n.description)}</p>` : ''}
      <div class="grid grid-cols-3 gap-4 text-sm">
        <div class="bg-slate-50 p-3 rounded"><div class="text-slate-400">预计时长</div><div class="font-semibold">${n.estimated_hours} 小时</div></div>
        <div class="bg-slate-50 p-3 rounded"><div class="text-slate-400">已学时长</div><div class="font-semibold">${n.spent_hours.toFixed(1)} 小时</div></div>
        <div class="bg-slate-50 p-3 rounded"><div class="text-slate-400">更新于</div><div class="font-semibold text-xs">${App.escapeHtml(n.updated_at)}</div></div>
      </div>
      ${n.resource_url ? `<a href="${App.escapeHtml(n.resource_url)}" target="_blank" class="inline-block mt-3 text-brand-600 text-sm hover:underline">🔗 资源链接</a>` : ''}`;
  }

  function renderLogs(logs) {
    const el = document.getElementById('logs-list');
    if (!logs.length) {
      el.innerHTML = `<p class="text-slate-500">暂无学习日志，点击「+ 记录学习」开始</p>`;
      return;
    }
    el.innerHTML = logs.map(l => `
      <div class="bg-white rounded-lg shadow p-4">
        <div class="flex items-center justify-between mb-1">
          <span class="font-medium text-brand-600">⏱ ${l.hours} 小时</span>
          <span class="text-xs text-slate-400">${formatDate(l.created_at)}</span>
        </div>
        ${l.content ? `<p class="text-slate-700 text-sm whitespace-pre-wrap">${App.escapeHtml(l.content)}</p>` : ''}
      </div>`).join('');
  }

  function formatDate(iso) {
    const d = new Date(iso);
    const p = (x) => String(x).padStart(2, '0');
    return `${d.getFullYear()}-${p(d.getMonth()+1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
  }

  load();
})();
