// stats.js - 统计看板：概览卡片 + 饼图/雷达图/时间线。单一职责：可视化渲染。
(function () {
  if (!App.requireAuth()) return;
  const TREE_ID = window.TREE_ID;
  document.getElementById('back-to-tree').href = `/trees/${TREE_ID}`;

  const STATUS_LABEL = {
    not_started: '未开始', learning: '学习中', mastered: '已掌握', expert: '已精通'
  };
  const STATUS_COLOR = {
    not_started: '#94a3b8', learning: '#f59e0b', mastered: '#3b82f6', expert: '#10b981'
  };

  let pie, radar, timeline;

  async function load() {
    try {
      const [stats, radarData] = await Promise.all([
        App.API.get(`/api/v1/trees/${TREE_ID}/stats`),
        App.API.get(`/api/v1/trees/${TREE_ID}/radar`),
      ]);
      renderOverview(stats);
      renderPie(stats);
      renderRadar(radarData);
      renderTimeline(stats.timeline || []);
    } catch (e) {
      document.getElementById('stats-overview').innerHTML =
        `<p class="text-red-500 col-span-full">${App.escapeHtml(e.message)}</p>`;
    }
  }

  function renderOverview(s) {
    document.getElementById('stats-overview').innerHTML = [
      card('总进度', s.percentage + '%', s.mastered + '/' + s.total_nodes + ' 已掌握'),
      card('累计时长', s.total_hours.toFixed(1) + 'h', '小时'),
      card('活跃天数', s.days_active + ' 天', '有学习记录'),
      card('状态分布',
        (s.status_distribution.mastered || 0) + (s.status_distribution.expert || 0),
        '已掌握/精通节点'),
    ].join('');
    function card(title, value, sub) {
      return `<div class="bg-white rounded-lg shadow p-4">
        <div class="text-sm text-slate-400">${title}</div>
        <div class="text-2xl font-bold text-brand-600 mt-1">${value}</div>
        <div class="text-xs text-slate-400 mt-1">${sub}</div></div>`;
    }
  }

  function renderPie(s) {
    const ctx = document.getElementById('pie-chart');
    if (pie) pie.destroy();
    const dist = s.status_distribution || {};
    const labels = Object.keys(dist).map(k => STATUS_LABEL[k] || k);
    const data = Object.keys(dist).map(k => dist[k]);
    const colors = Object.keys(dist).map(k => STATUS_COLOR[k] || '#94a3b8');
    pie = new Chart(ctx, {
      type: 'doughnut',
      data: { labels, datasets: [{ data, backgroundColor: colors }] },
      options: { plugins: { legend: { position: 'bottom' } } }
    });
  }

  function renderRadar(r) {
    const ctx = document.getElementById('radar-chart');
    if (radar) radar.destroy();
    radar = new Chart(ctx, {
      type: 'radar',
      data: { labels: r.labels, datasets: [{
        label: '掌握度', data: r.values,
        backgroundColor: 'rgba(99,102,241,0.2)', borderColor: '#6366f1',
        pointBackgroundColor: '#6366f1'
      }] },
      options: { scales: { r: { min: 0, max: 100, ticks: { display: false } } } }
    });
  }

  function renderTimeline(tl) {
    const ctx = document.getElementById('timeline-chart');
    if (timeline) timeline.destroy();
    // 补齐近 30 天空缺
    const days = [];
    const today = new Date();
    const map = {};
    tl.forEach(p => map[p.date] = p.hours);
    for (let i = 29; i >= 0; i--) {
      const d = new Date(today); d.setDate(d.getDate() - i);
      const key = d.toISOString().slice(0, 10);
      days.push({ key, hours: map[key] || 0 });
    }
    timeline = new Chart(ctx, {
      type: 'bar',
      data: {
        labels: days.map(d => d.key.slice(5)),
        datasets: [{ label: '学习时长(h)', data: days.map(d => d.hours), backgroundColor: '#6366f1' }]
      },
      options: { plugins: { legend: { display: false } }, scales: { y: { beginAtZero: true } } }
    });
  }

  load();
})();
