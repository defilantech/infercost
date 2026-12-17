const REFRESH_MS = 15000;

const state = {
  autoRefresh: true,
  timerId: null,
  providerFilter: 'all',
  compareData: null,
};

const $ = (id) => document.getElementById(id);

function fmtUSD(val, digits = 2) {
  if (typeof val !== 'number' || Number.isNaN(val)) return '—';
  const abs = Math.abs(val);
  const formatted = abs.toLocaleString('en-US', {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });
  return val < 0 ? `-$${formatted}` : `$${formatted}`;
}

function fmtHourly(val) {
  if (typeof val !== 'number' || Number.isNaN(val)) return '—';
  if (val > 0 && val < 0.01) return fmtUSD(val, 4);
  return fmtUSD(val, 2);
}

function fmtTokens(n) {
  if (typeof n !== 'number' || Number.isNaN(n)) return '0';
  if (n >= 1e9) return `${(n / 1e9).toFixed(2)}B`;
  if (n >= 1e6) return `${(n / 1e6).toFixed(2)}M`;
  if (n >= 1e3) return `${(n / 1e3).toFixed(1)}K`;
  return Math.round(n).toLocaleString('en-US');
}

function fmtDurationHours(hours) {
  if (typeof hours !== 'number' || hours <= 0) return '';
  if (hours < 1) return `${Math.round(hours * 60)}m uptime`;
  if (hours < 48) return `${hours.toFixed(1)}h uptime`;
  return `${(hours / 24).toFixed(1)}d uptime`;
}

function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === 'className') node.className = v;
    else if (k === 'textContent') node.textContent = v;
    else if (k.startsWith('style:')) node.style[k.slice(6)] = v;
    else node.setAttribute(k, v);
  }
  for (const child of children) {
    if (child == null) continue;
    node.append(typeof child === 'string' ? document.createTextNode(child) : child);
  }
  return node;
}

async function fetchJSON(url) {
  const res = await fetch(url, { headers: { Accept: 'application/json' } });
  let body = null;
  try {
    body = await res.json();
  } catch {
    body = null;
  }
  return { ok: res.ok, status: res.status, body };
}

function setBanner(title, message, isError = false) {
  const banner = $('banner-area');
  banner.replaceChildren(
    el('h3', { textContent: title }),
    el('p', { textContent: message }),
  );
  banner.classList.remove('hidden', 'error');
  if (isError) banner.classList.add('error');
}

function clearBanner() {
  $('banner-area').classList.add('hidden');
}

function setStatus(kind, label) {
  const indicator = $('status-dot');
  indicator.className = `status-indicator ${kind}`;
  $('last-updated').textContent = label;
}

function renderOverview(cost, models) {
  if (!cost) {
    $('profile-pill').textContent = 'No CostProfile';
    $('hardware-subtitle').textContent = 'Apply a CostProfile CR to begin tracking infrastructure economics.';
    $('uptime-meta').textContent = '';
    $('kpi-hourly').textContent = '—';
    $('kpi-hourly-sub').textContent = 'Waiting for first reconcile';
    $('kpi-monthly').textContent = '—';
    $('kpi-yearly-sub').textContent = '730 hrs/mo';
    $('kpi-power').textContent = '—';
    $('kpi-power-sub').textContent = 'DCGM / Metal / TDP';
    $('kpi-mtok').textContent = '—';
    $('kpi-mtok-sub').textContent = 'No active inference pods';
    $('breakdown-legend').replaceChildren();
    $('breakdown-bar').replaceChildren();
    $('spec-strip').replaceChildren(
      el('span', { textContent: 'Tip: kubectl apply -f config/samples/costprofiles/ for ready-to-use GPU profiles.' }),
    );
    return;
  }

  $('profile-pill').textContent = `${cost.profileName} · ${cost.gpuCount}× ${cost.gpuModel}`;
  $('profile-pill').classList.remove('pill-muted');
  $('hardware-subtitle').textContent = `${cost.gpuCount}× ${cost.gpuModel} (${cost.profileName})`;
  $('uptime-meta').textContent = fmtDurationHours(cost.uptimeHours);

  $('kpi-hourly').textContent = `${fmtHourly(cost.hourlyCostUSD)}/hr`;
  const parts = [
    `Amort ${fmtHourly(cost.amortizationPerHourUSD)}`,
    `Elec ${fmtHourly(cost.electricityPerHourUSD)}`,
  ];
  if (cost.facilityPerHourUSD > 0) {
    parts.push(`Facility ${fmtHourly(cost.facilityPerHourUSD)}`);
  }
  $('kpi-hourly-sub').textContent = parts.join(' · ');

  $('kpi-monthly').textContent = `${fmtUSD(cost.monthlyProjectedUSD, 0)}/mo`;
  $('kpi-yearly-sub').textContent = `730 hrs/mo · Yearly: ${fmtUSD(cost.yearlyProjectedUSD, 0)}/yr`;

  $('kpi-power').textContent = `${Math.round(cost.powerDrawWatts)} W`;
  const effectiveW = Math.round(cost.powerDrawWatts * (cost.pueFactor || 1));
  $('kpi-power-sub').textContent = `PUE ${(cost.pueFactor || 1).toFixed(2)} · Facility draw ${effectiveW} W`;

  // Blended $/1M tokens across scraped models
  const totalTokPerHr = (models || []).reduce((acc, m) => acc + (m.tokensPerHour || 0), 0);
  if (totalTokPerHr > 0 && cost.hourlyCostUSD > 0) {
    const blended = (cost.hourlyCostUSD / totalTokPerHr) * 1e6;
    $('kpi-mtok').textContent = fmtUSD(blended, 4);
    $('kpi-mtok-sub').textContent = `${fmtTokens(totalTokPerHr)} tok/hr across ${models.length} model(s)`;
  } else {
    $('kpi-mtok').textContent = 'Idle';
    $('kpi-mtok-sub').textContent = models && models.length > 0
      ? `${models.length} model(s) discovered, 0 tok/hr`
      : 'No inference pods scraped yet';
  }

  // Stacked breakdown bar
  const total = cost.hourlyCostUSD || 0;
  const segments = [
    { label: 'Amortization', value: cost.amortizationPerHourUSD || 0, cls: 'swatch-amort' },
    { label: 'Electricity', value: cost.electricityPerHourUSD || 0, cls: 'swatch-elec' },
    { label: 'Facility', value: cost.facilityPerHourUSD || 0, cls: 'swatch-facility' },
  ].filter((s) => s.value > 0);

  const legend = $('breakdown-legend');
  const bar = $('breakdown-bar');
  legend.replaceChildren();
  bar.replaceChildren();

  for (const seg of segments) {
    const pct = total > 0 ? (seg.value / total) * 100 : 0;
    legend.append(
      el(
        'span',
        { className: 'legend-item' },
        el('span', { className: `swatch ${seg.cls}` }),
        `${seg.label}: ${fmtHourly(seg.value)}/hr (${pct.toFixed(0)}%)`,
      ),
    );
    bar.append(
      el('div', {
        className: `bar-seg ${seg.cls}`,
        'style:width': `${pct.toFixed(2)}%`,
        title: `${seg.label}: ${fmtHourly(seg.value)}/hr (${pct.toFixed(1)}%)`,
      }),
    );
  }

  $('spec-strip').replaceChildren(
    el('span', {}, 'Purchase: ', el('strong', { textContent: fmtUSD(cost.purchasePriceUSD, 0) })),
    el('span', {}, 'Amortization: ', el('strong', { textContent: `${cost.amortizationYears} yr` })),
    el('span', {}, 'Electricity: ', el('strong', { textContent: `$${(cost.ratePerKWh || 0).toFixed(3)}/kWh` })),
    el('span', {}, 'PUE: ', el('strong', { textContent: `${(cost.pueFactor || 1).toFixed(2)}` })),
  );
}

function renderComparisons() {
  const data = state.compareData;
  const tbody = $('comparison-tbody');
  const footer = $('pricing-footer');
  tbody.replaceChildren();
  footer.replaceChildren();

  const rows = (data && Array.isArray(data.comparisons)) ? data.comparisons : [];
  const filtered = state.providerFilter === 'all'
    ? rows
    : rows.filter((r) => r.provider === state.providerFilter);

  if (filtered.length === 0) {
    tbody.append(
      el('tr', {}, el('td', {
        colspan: '7',
        className: 'empty-cell',
        textContent: rows.length === 0
          ? 'No cloud comparison data yet — waiting for token usage and CostProfile data.'
          : `No models matching provider "${state.providerFilter}".`,
      })),
    );
  } else {
    for (const c of filtered) {
      const savingPositive = c.savingsUSD >= 0;
      const badgeCls = savingPositive ? 'badge-ok' : 'badge-bad';
      const pctText = `${c.savingsPercent >= 0 ? '+' : ''}${c.savingsPercent.toFixed(1)}%`;
      const savingsLabel = `${fmtUSD(c.savingsUSD, 2)} (${pctText})`;

      tbody.append(
        el(
          'tr',
          {},
          el('td', { textContent: c.provider }),
          el('td', {}, el('code', { textContent: c.model })),
          el('td', { className: 'num', textContent: fmtUSD(c.inputPerMillionTokensUSD, 2) }),
          el('td', { className: 'num', textContent: fmtUSD(c.outputPerMillionTokensUSD, 2) }),
          el('td', { className: 'num', textContent: fmtUSD(c.cloudCostUSD, 2) }),
          el('td', { className: 'num', textContent: fmtUSD(c.onPremCostUSD, 2) }),
          el('td', { className: 'num' }, el('span', { className: `badge ${badgeCls}`, textContent: savingsLabel })),
        ),
      );
    }
  }

  if (data) {
    const left = el('span', {
      textContent: `${data.disclaimer || ''} ${data.lastVerified ? `· Pricing verified: ${data.lastVerified}` : ''}`,
    });
    const right = el('span', {});
    if (data.pricingSources && typeof data.pricingSources === 'object') {
      const entries = Object.entries(data.pricingSources);
      entries.forEach(([provider, url], idx) => {
        if (idx > 0) right.append(' · ');
        if (typeof url === 'string' && (url.startsWith('https://') || url.startsWith('http://'))) {
          right.append(el('a', { href: url, target: '_blank', rel: 'noopener', textContent: provider }));
        } else {
          right.append(`${provider}: ${url}`);
        }
      });
    }
    footer.append(left, right);
  }
}

function renderBreakEven(items) {
  const grid = $('breakeven-grid');
  grid.replaceChildren();

  if (!items || items.length === 0) {
    grid.append(el('div', {
      className: 'card empty-card',
      textContent: 'No break-even analysis yet — populated once CostProfile and UsageReport reconcile.',
    }));
    return;
  }

  for (const item of items) {
    const pct = Math.max(0, item.percentOfBreakEven || 0);
    const barPct = Math.min(100, pct);
    const isBeat = pct >= 100;
    const badgeCls = isBeat ? 'badge-ok' : (pct >= 50 ? 'badge-warn' : 'badge-bad');
    const fillCls = isBeat ? '' : (pct >= 50 ? 'warn' : 'bad');

    grid.append(
      el(
        'article',
        { className: 'card metric-card' },
        el(
          'div',
          { className: 'metric-card-head' },
          el(
            'div',
            {},
            el('div', { className: 'metric-card-title', textContent: item.model }),
            el('div', { className: 'metric-card-sub', textContent: item.provider }),
          ),
          el('span', { className: `badge ${badgeCls}`, textContent: `${pct.toFixed(0)}%` }),
        ),
        el('div', { className: 'progress-track' }, el('div', {
          className: `progress-fill ${fillCls}`,
          'style:width': `${barPct.toFixed(1)}%`,
        })),
        el(
          'div',
          { className: 'metric-stats' },
          el('span', {}, 'Current: ', el('strong', { textContent: `${fmtTokens(item.currentUtilizationTokensPerDay)}/day` })),
          el('span', {}, 'Break-even: ', el('strong', { textContent: `${fmtTokens(item.breakEvenTokensPerDay)}/day` })),
        ),
        item.verdict ? el('div', { className: 'verdict-text', textContent: item.verdict }) : null,
      ),
    );
  }
}

function renderModels(models) {
  const tbody = $('models-tbody');
  tbody.replaceChildren();

  const list = Array.isArray(models) ? models : [];
  $('models-count').textContent = `${list.length} pod(s)`;

  if (list.length === 0) {
    tbody.append(el('tr', {}, el('td', {
      colspan: '8',
      className: 'empty-cell',
      textContent: 'No inference pods discovered yet. Annotate llama.cpp or vLLM pods so InferCost can scrape /metrics.',
    })));
    return;
  }

  for (const m of list) {
    const statusBadge = m.isActive
      ? el('span', { className: 'badge badge-ok', textContent: 'Active' })
      : el('span', { className: 'badge badge-muted', textContent: 'Idle' });

    tbody.append(
      el(
        'tr',
        {},
        el('td', {}, el('strong', { textContent: m.model || 'unknown' })),
        el('td', { textContent: m.namespace || '—' }),
        el('td', {}, el('code', { textContent: m.pod || '—' })),
        el('td', { className: 'num', textContent: fmtTokens(m.inputTokens) }),
        el('td', { className: 'num', textContent: fmtTokens(m.outputTokens) }),
        el('td', { className: 'num', textContent: (m.tokensPerSec || 0).toFixed(1) }),
        el('td', { className: 'num', textContent: m.costPerMillionTokensUSD > 0 ? fmtUSD(m.costPerMillionTokensUSD, 4) : '—' }),
        el('td', {}, statusBadge),
      ),
    );
  }
}

function renderNamespaces(nsCosts) {
  const tbody = $('namespaces-tbody');
  tbody.replaceChildren();

  const list = Array.isArray(nsCosts) ? nsCosts : [];
  if (list.length === 0) {
    tbody.append(el('tr', {}, el('td', {
      colspan: '5',
      className: 'empty-cell',
      textContent: 'No namespace cost attribution yet.',
    })));
    return;
  }

  const totalSpend = list.reduce((acc, n) => acc + (n.estimatedCostUSD || 0), 0);

  for (const ns of list) {
    const sharePct = totalSpend > 0 ? ((ns.estimatedCostUSD || 0) / totalSpend) * 100 : 0;
    const modelsList = Array.isArray(ns.models) && ns.models.length > 0 ? ns.models.join(', ') : '—';

    tbody.append(
      el(
        'tr',
        {},
        el('td', {}, el('strong', { textContent: ns.namespace })),
        el('td', { textContent: modelsList }),
        el('td', { className: 'num', textContent: fmtTokens(ns.tokenCount) }),
        el('td', { className: 'num', textContent: fmtUSD(ns.estimatedCostUSD, 2) }),
        el(
          'td',
          {},
          el(
            'div',
            { className: 'share-cell' },
            el('div', { className: 'share-bar' }, el('div', {
              className: 'share-fill',
              'style:width': `${Math.min(100, sharePct).toFixed(1)}%`,
            })),
            el('span', { className: 'num', textContent: `${sharePct.toFixed(0)}%` }),
          ),
        ),
      ),
    );
  }
}

function renderBudgets(budgets) {
  const grid = $('budgets-grid');
  grid.replaceChildren();

  const list = Array.isArray(budgets) ? budgets : [];
  $('budgets-count').textContent = `${list.length} budget(s)`;

  if (list.length === 0) {
    grid.append(el('div', {
      className: 'card empty-card',
      textContent: 'No TokenBudget resources configured. Create a TokenBudget CR to track per-namespace monthly spend limits and PrometheusRule alerts.',
    }));
    return;
  }

  for (const b of list) {
    const pct = Math.max(0, b.utilizationPercent || 0);
    const status = (b.status || 'ok').toLowerCase();
    const badgeCls = status === 'exceeded' ? 'badge-bad' : (status === 'warning' ? 'badge-warn' : 'badge-ok');
    const fillCls = status === 'exceeded' ? 'bad' : (status === 'warning' ? 'warn' : '');

    grid.append(
      el(
        'article',
        { className: 'card metric-card' },
        el(
          'div',
          { className: 'metric-card-head' },
          el(
            'div',
            {},
            el('div', { className: 'metric-card-title', textContent: b.name }),
            el('div', { className: 'metric-card-sub', textContent: `namespace: ${b.namespace}` }),
          ),
          el('span', { className: `badge ${badgeCls}`, textContent: status.toUpperCase() }),
        ),
        el('div', { className: 'progress-track' }, el('div', {
          className: `progress-fill ${fillCls}`,
          'style:width': `${Math.min(100, pct).toFixed(1)}%`,
        })),
        el(
          'div',
          { className: 'metric-stats' },
          el('span', {}, 'Spend: ', el('strong', { textContent: fmtUSD(b.currentSpendUSD, 2) })),
          el('span', {}, 'Limit: ', el('strong', { textContent: `${fmtUSD(b.monthlyLimitUSD, 2)} (${pct.toFixed(0)}%)` })),
        ),
      ),
    );
  }
}

async function refreshAll() {
  try {
    const [costRes, modelsRes, compareRes, breakEvenRes, nsRes, budgetsRes] = await Promise.all([
      fetchJSON('/api/v1/costs/current'),
      fetchJSON('/api/v1/models'),
      fetchJSON('/api/v1/compare'),
      fetchJSON('/api/v1/break-even'),
      fetchJSON('/api/v1/costs/by-namespace'),
      fetchJSON('/api/v1/budgets'),
    ]);

    const cost = costRes.ok ? costRes.body : null;
    const models = modelsRes.ok && modelsRes.body ? modelsRes.body.models : [];
    const breakEven = breakEvenRes.ok && breakEvenRes.body ? breakEvenRes.body.breakEven : [];
    const nsCosts = nsRes.ok && nsRes.body ? nsRes.body.namespaceCosts : [];
    const budgets = budgetsRes.ok && budgetsRes.body ? budgetsRes.body.budgets : [];

    state.compareData = compareRes.ok ? compareRes.body : null;

    if (!costRes.ok && costRes.status === 503) {
      setBanner(
        'Waiting for first CostProfile reconciliation',
        'InferCost controller is running, but no CostProfile status has been recorded yet. Apply a CostProfile manifest and this view will populate automatically.',
      );
      setStatus('warn', `Waiting · ${new Date().toLocaleTimeString()}`);
    } else if (!costRes.ok) {
      setBanner('Unable to load cost data', `GET /api/v1/costs/current returned HTTP ${costRes.status}.`, true);
      setStatus('err', 'API error');
    } else {
      clearBanner();
      setStatus('ok', `Updated ${new Date().toLocaleTimeString()}`);
    }

    renderOverview(cost, models);
    renderComparisons();
    renderBreakEven(breakEven);
    renderModels(models);
    renderNamespaces(nsCosts);
    renderBudgets(budgets);
  } catch (err) {
    setBanner('Connection error', `Could not reach the InferCost REST API: ${err.message}`, true);
    setStatus('err', 'Disconnected');
  }
}

function scheduleRefresh() {
  if (state.timerId) clearInterval(state.timerId);
  if (state.autoRefresh) {
    state.timerId = setInterval(refreshAll, REFRESH_MS);
  }
}

function initInteractions() {
  $('manual-refresh').addEventListener('click', () => {
    refreshAll();
  });

  $('toggle-refresh').addEventListener('click', (e) => {
    state.autoRefresh = !state.autoRefresh;
    e.currentTarget.textContent = state.autoRefresh ? 'Auto: 15s' : 'Auto: Paused';
    scheduleRefresh();
  });

  $('provider-filters').addEventListener('click', (e) => {
    const btn = e.target.closest('.chip');
    if (!btn) return;
    state.providerFilter = btn.dataset.provider || 'all';
    for (const chip of $('provider-filters').querySelectorAll('.chip')) {
      chip.classList.toggle('active', chip === btn);
    }
    renderComparisons();
  });

  const navLinks = document.querySelectorAll('.nav-link');
  for (const link of navLinks) {
    link.addEventListener('click', () => {
      for (const l of navLinks) l.classList.toggle('active', l === link);
    });
  }
}

initInteractions();
refreshAll();
scheduleRefresh();
