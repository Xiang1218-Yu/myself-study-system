// goals.js - 学习目标页：列表、新建、编辑、删除、进度展示。单一职责。
(function () {
  if (!App.requireAuth()) return;

  const list = document.getElementById('goals-list');
  const modal = document.getElementById('goal-form-modal');
  const form = document.getElementById('goal-form');
  const nodeSelect = form.querySelector('[name=node_ids]');

  document.getElementById('new-goal-btn').onclick = () => openModal(null);
  document.getElementById('cancel-goal').onclick = () => modal.classList.add('hidden');

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const id = fd.get('id');
    const selected = Array.from(nodeSelect.selectedOptions).map(o => o.value);
    const body = {
      title: fd.get('title'),
      description: fd.get('description') || '',
      target_date: fd.get('target_date') || '',
      status: fd.get('status'),
      node_ids: selected,
    };
    try {
      if (id) {
        await App.API.put(`/api/v1/goals/${id}`, body);
      } else {
        await App.API.post('/api/v1/goals', body);
      }
      modal.classList.add('hidden');
      App.toast('已保存');
      load();
    } catch (err) {
      const el = document.getElementById('goal-form-error');
      el.textContent = err.message; el.classList.remove('hidden');
    }
  });

  async function loadNodeOptions(selectedIDs) {
    try {
      // 拉取所有技能树的节点用于选择。简单起见，先取所有树再取节点。
      const trees = await App.API.get('/api/v1/trees') || [];
      nodeSelect.innerHTML = '';
      for (const t of trees) {
        const detail = await App.API.get(`/api/v1/trees/${t.id}`);
        (detail.nodes || []).forEach(n => {
          const opt = document.createElement('option');
          opt.value = n.id; opt.textContent = `[${t.name}] ${n.name}`;
          if (selectedIDs && selectedIDs.includes(n.id)) opt.selected = true;
          nodeSelect.appendChild(opt);
        });
      }
      if (nodeSelect.children.length === 0) {
        nodeSelect.innerHTML = '<option value="" disabled>暂无技能节点</option>';
      }
    } catch (e) { nodeSelect.innerHTML = `<option disabled>${App.escapeHtml(e.message)}</option>`; }
  }

  async function openModal(goal) {
    form.reset();
    form.id.value = goal ? goal.id : '';
    if (goal) {
      form.title.value = goal.title;
      form.description.value = goal.description || '';
      form.target_date.value = goal.target_date || '';
      form.status.value = goal.status;
      await loadNodeOptions(goal.node_ids || []);
    } else {
      form.status.value = 'active';
      await loadNodeOptions([]);
    }
    modal.classList.remove('hidden');
  }

  async function load() {
    try {
      const goals = await App.API.get('/api/v1/goals') || [];
      render(goals);
    } catch (e) {
      list.innerHTML = `<p class="text-red-500">${App.escapeHtml(e.message)}</p>`;
    }
  }

  function render(goals) {
    if (!goals.length) {
      list.innerHTML = `<div class="text-center py-12 text-slate-400 bg-white rounded-lg shadow">
        <p class="text-4xl mb-2">🎯</p><p>还没有学习目标，创建一个吧</p></div>`;
      return;
    }
    list.innerHTML = goals.map(g => {
      const statusCls = g.status === 'completed' ? 'bg-emerald-100 text-emerald-700'
        : g.status === 'expired' ? 'bg-red-100 text-red-700' : 'bg-amber-100 text-amber-700';
      const statusLabel = { active: '进行中', completed: '已完成', expired: '已过期' }[g.status] || g.status;
      const bar = g.total > 0
        ? `<div class="bg-slate-100 rounded h-2 mt-2 overflow-hidden"><div class="bg-brand-500 h-full" style="width:${g.percentage}%"></div></div>` : '';
      return `
      <div class="bg-white rounded-lg shadow p-4">
        <div class="flex items-center justify-between">
          <h3 class="font-semibold">${App.escapeHtml(g.title)}</h3>
          <span class="text-xs px-2 py-0.5 rounded ${statusCls}">${statusLabel}</span>
        </div>
        ${g.description ? `<p class="text-sm text-slate-500 mt-1">${App.escapeHtml(g.description)}</p>` : ''}
        <div class="flex items-center justify-between text-xs text-slate-500 mt-2">
          <span>截止：${g.target_date || '无'}</span>
          <span>进度：${g.completed}/${g.total} (${g.percentage}%)</span>
        </div>
        ${bar}
        <div class="flex gap-2 mt-3">
          <button class="text-sm text-brand-600" onclick="editGoal('${g.id}')">编辑</button>
          <button class="text-sm text-red-500" onclick="deleteGoal('${g.id}')">删除</button>
        </div>
      </div>`;
    }).join('');
  }

  window.editGoal = async (id) => {
    try {
      const goals = await App.API.get('/api/v1/goals') || [];
      openModal(goals.find(g => g.id === id));
    } catch (e) { App.toast(e.message, 'error'); }
  };
  window.deleteGoal = async (id) => {
    if (!confirm('删除该目标？')) return;
    try { await App.API.del(`/api/v1/goals/${id}`); App.toast('已删除'); load(); }
    catch (e) { App.toast(e.message, 'error'); }
  };

  load();
})();
