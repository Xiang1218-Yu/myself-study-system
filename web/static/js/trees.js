// trees.js - 技能树列表页逻辑。单一职责：列表展示与新建。
(function () {
  if (!App.requireAuth()) return;

  const list = document.getElementById('trees-list');
  const newBtn = document.getElementById('new-tree-btn');
  const newForm = document.getElementById('new-tree-form');
  const cancelBtn = document.getElementById('cancel-new-tree');

  newBtn.onclick = () => newForm.classList.toggle('hidden');
  cancelBtn.onclick = () => newForm.classList.add('hidden');

  newForm.querySelector('form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const body = {
      name: fd.get('name'), description: fd.get('description') || '',
      domain: fd.get('domain') || '', is_public: fd.get('is_public') === 'on',
    };
    try {
      await App.API.post('/api/v1/trees', body);
      App.toast('创建成功');
      newForm.classList.add('hidden');
      e.target.reset();
      load();
    } catch (err) { App.toast(err.message, 'error'); }
  });

  async function load() {
    try {
      const trees = await App.API.get('/api/v1/trees');
      render(trees || []);
    } catch (e) {
      list.innerHTML = `<p class="text-red-500 col-span-full">${App.escapeHtml(e.message)}</p>`;
    }
  }

  function render(trees) {
    if (!trees.length) {
      list.innerHTML = `<div class="col-span-full text-center py-12 text-slate-400">
        <p class="text-4xl mb-2">🌿</p>
        <p>还没有技能树，点击右上角创建第一棵吧</p></div>`;
      return;
    }
    list.innerHTML = trees.map(t => `
      <div class="bg-white rounded-lg shadow p-4 hover:shadow-md transition cursor-pointer flex flex-col"
           onclick="location.href='/trees/${t.id}'">
        <div class="flex items-start justify-between">
          <h3 class="font-semibold text-lg">${App.escapeHtml(t.name)}</h3>
          <span class="text-xs px-2 py-0.5 rounded ${t.is_public ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'}">
            ${t.is_public ? '公开' : '私有'}
          </span>
        </div>
        <p class="text-slate-500 text-sm mt-1 flex-1">${App.escapeHtml(t.description || '暂无描述')}</p>
        <div class="flex items-center justify-between mt-3 text-xs text-slate-400">
          <span>${App.escapeHtml(t.domain || '未分类')}</span>
          <span>${t.node_count} 个节点</span>
        </div>
      </div>`).join('');
  }

  load();
})();
