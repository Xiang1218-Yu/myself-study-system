// tree-detail.js - 技能树详情页：树形展示、添加节点、状态切换、拖拽排序、导出。
// 单一职责：节点树的交互与渲染。
(function () {
  if (!App.requireAuth()) return;
  const TREE_ID = window.TREE_ID;
  const tree = document.getElementById('node-tree');

  const STATUS_META = {
    not_started: { label: '未开始', cls: 'bg-slate-100 text-slate-600' },
    learning:    { label: '学习中', cls: 'bg-amber-100 text-amber-700' },
    mastered:    { label: '已掌握', cls: 'bg-blue-100 text-blue-700' },
    expert:      { label: '已精通', cls: 'bg-emerald-100 text-emerald-700' },
  };

  // --- 模态框 ---
  const modal = document.getElementById('node-form-modal');
  const form = document.getElementById('node-form');
  document.getElementById('add-root-node').onclick = () => openModal(null);
  document.getElementById('cancel-node').onclick = () => modal.classList.add('hidden');

  function openModal(parentID) {
    form.reset();
    form.parent_id.value = parentID || '';
    modal.classList.remove('hidden');
  }

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const fd = new FormData(e.target);
    const body = {
      parent_id: fd.get('parent_id') || null,
      name: fd.get('name'),
      description: fd.get('description') || '',
      status: fd.get('status'),
      estimated_hours: parseInt(fd.get('estimated_hours') || '0', 10),
      resource_url: fd.get('resource_url') || '',
    };
    try {
      await App.API.post(`/api/v1/trees/${TREE_ID}/nodes`, body);
      modal.classList.add('hidden');
      App.toast('已添加');
      load();
    } catch (err) {
      const el = document.getElementById('node-form-error');
      el.textContent = err.message; el.classList.remove('hidden');
    }
  });

  // --- 渲染 ---
  async function load() {
    try {
      const data = await App.API.get(`/api/v1/trees/${TREE_ID}`);
      renderMeta(data.tree);
      renderNodes(data.nodes || []);
    } catch (e) {
      tree.innerHTML = `<p class="text-red-500">${App.escapeHtml(e.message)}</p>`;
    }
  }

  function renderMeta(t) {
    document.getElementById('tree-name').textContent = t.name;
    document.getElementById('tree-desc').textContent =
      (t.domain ? '[' + t.domain + '] ' : '') + (t.description || '');
    document.getElementById('stats-link').href = `/trees/${TREE_ID}/stats`;
  }

  function renderNodes(nodes) {
    if (!nodes.length) {
      tree.innerHTML = `<div class="text-center py-12 text-slate-400">
        <p class="text-4xl mb-2">🌳</p><p>还没有节点，点击右上角「+ 根节点」开始</p></div>`;
      return;
    }
    tree.innerHTML = nodes.map(n => renderNode(n, 0)).join('');
    bindNodeEvents();
    bindDrag();
  }

  function renderNode(n, depth) {
    const meta = STATUS_META[n.status] || STATUS_META.not_started;
    const pad = 12 + depth * 24;
    const childrenHtml = (n.children && n.children.length)
      ? n.children.map(c => renderNode(c, depth + 1)).join('') : '';
    return `
    <div class="node-item" data-id="${n.id}" data-parent="${n.parent_id || ''}" draggable="true" style="margin-left:${pad}px">
      <div class="flex items-center gap-2 py-2 border-b border-slate-100 group">
        <span class="cursor-grab text-slate-300 hover:text-slate-500" title="拖拽排序">⠿</span>
        <a href="/trees/${TREE_ID}/nodes/${n.id}" class="font-medium hover:text-brand-600">${App.escapeHtml(n.name)}</a>
        <span class="text-xs px-2 py-0.5 rounded ${meta.cls}" data-status-badge="${n.id}">${meta.label}</span>
        <span class="text-xs text-slate-400">${n.estimated_hours}h · ${n.spent_hours.toFixed(1)}h已学</span>
        <div class="flex-1"></div>
        <div class="flex gap-1 opacity-0 group-hover:opacity-100 transition">
          <select class="text-xs border rounded px-1 py-0.5" data-status-select="${n.id}">
            ${Object.entries(STATUS_META).map(([k,v]) =>
              `<option value="${k}" ${k===n.status?'selected':''}>${v.label}</option>`).join('')}
          </select>
          <button class="text-xs text-brand-600" data-add-child="${n.id}">+子</button>
          <button class="text-xs text-red-500" data-delete="${n.id}">×</button>
        </div>
      </div>
      <div class="ml-6">${childrenHtml}</div>
    </div>`;
  }

  // --- 事件绑定 ---
  function bindNodeEvents() {
    tree.querySelectorAll('[data-status-select]').forEach(sel => {
      sel.onchange = async (e) => {
        const id = e.target.getAttribute('data-status-select');
        try {
          await App.API.put(`/api/v1/nodes/${id}/status`, { status: e.target.value });
          App.toast('状态已更新');
          load();
        } catch (err) { App.toast(err.message, 'error'); }
      };
    });
    tree.querySelectorAll('[data-add-child]').forEach(btn => {
      btn.onclick = (e) => {
        e.stopPropagation();
        openModal(e.target.getAttribute('data-add-child'));
      };
    });
    tree.querySelectorAll('[data-delete]').forEach(btn => {
      btn.onclick = async (e) => {
        e.stopPropagation();
        const id = e.target.getAttribute('data-delete');
        if (!confirm('删除该节点及其所有子节点？')) return;
        try {
          await App.API.del(`/api/v1/nodes/${id}`);
          App.toast('已删除');
          load();
        } catch (err) { App.toast(err.message, 'error'); }
      };
    });
  }

  // --- 拖拽排序（简版：扁平同级拖拽） ---
  let dragID = null;
  function bindDrag() {
    tree.querySelectorAll('.node-item').forEach(item => {
      item.ondragstart = (e) => {
        dragID = item.getAttribute('data-id');
        e.dataTransfer.effectAllowed = 'move';
        item.classList.add('opacity-50');
      };
      item.ondragend = () => item.classList.remove('opacity-50');
      item.ondragover = (e) => { e.preventDefault(); item.classList.add('bg-brand-50'); };
      item.ondragleave = () => item.classList.remove('bg-brand-50');
      item.ondrop = async (e) => {
        e.preventDefault();
        item.classList.remove('bg-brand-50');
        const targetID = item.getAttribute('data-id');
        if (!dragID || dragID === targetID) return;
        // 把 dragID 移动为 targetID 的下一个同级：更新其 parent 为 target 的 parent，
        // sort_order 设为 target 的 order+1，其余同级顺延。
        const targetParent = item.getAttribute('data-parent') || null;
        const siblings = Array.from(tree.querySelectorAll(
          `.node-item[data-parent="${targetParent || ''}"]`));
        // 收集新的顺序：以 target 为基准插入
        let order = 0;
        const items = [];
        siblings.forEach(s => {
          const sid = s.getAttribute('data-id');
          if (sid === dragID) return;
          order++;
          if (sid === targetID) {
            // drag 插到 target 后面
            items.push({ id: sid, parent_id: targetParent || null, sort_order: order });
            order++;
            items.push({ id: dragID, parent_id: targetParent || null, sort_order: order });
          } else {
            items.push({ id: sid, parent_id: targetParent || null, sort_order: order });
          }
        });
        try {
          await App.API.put(`/api/v1/nodes/${dragID}/sort`, { items });
          App.toast('已调整顺序');
          load();
        } catch (err) { App.toast(err.message, 'error'); }
      };
    });
  }

  // --- 导出 ---
  document.getElementById('export-json').onclick = () =>
    download(`/api/v1/trees/${TREE_ID}/export/json`, 'tree.json');
  document.getElementById('export-md').onclick = () =>
    location.href = `/api/v1/trees/${TREE_ID}/export/markdown?token=` + App.Token.get();
  document.getElementById('export-pdf').onclick = () => {
    const w = window.open(`/api/v1/trees/${TREE_ID}/export/report?token=` + App.Token.get(), '_blank');
    // 报告页加载后提示打印
    setTimeout(() => { try { w.focus(); w.print(); } catch {} }, 800);
  };

  function download(url, filename) {
    fetch(url, { headers: { 'Authorization': 'Bearer ' + App.Token.get() } })
      .then(r => r.blob()).then(b => {
        const a = document.createElement('a');
        a.href = URL.createObjectURL(b); a.download = filename; a.click();
      });
  }

  load();
})();
