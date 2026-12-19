const fs = require('fs');
const path = require('path');

function loadRuleDescriptions() {
  const tsPath = path.join(__dirname, '..', 'web', 'src', 'data', 'rule-descriptions.ts');
  let source = fs.readFileSync(tsPath, 'utf8');

  source = source.replace(/export\s+interface\s+RuleDescription\s*\{[^}]+\}\s*/s, '');
  source = source.replace(/export\s+const\s+ruleDescriptions:\s*Record<[^>]+>\s*=/, 'const ruleDescriptions =');
  source = source.replace(/export\s+function\s+getRuleDescription[\s\S]*$/, '');

  const fn = new Function(source + '\nreturn ruleDescriptions;');
  return fn();
}

const ruleDescriptionsFromSource = loadRuleDescriptions();

const CATEGORIES = {
  on_page:               { label: 'On-Page SEO',          slug: 'on-page-seo' },
  content:               { label: 'Content Quality',       slug: 'content' },
  technical:             { label: 'Technical SEO',         slug: 'technical-seo' },
  links:                 { label: 'Links',                 slug: 'links' },
  performance:           { label: 'Performance',           slug: 'performance' },
  structured_data:       { label: 'Structured Data',       slug: 'structured-data' },
  security:              { label: 'Security',              slug: 'security' },
  accessibility:         { label: 'Accessibility',         slug: 'accessibility' },
  social:                { label: 'Social / Open Graph',   slug: 'social-open-graph' },
  mobile:                { label: 'Mobile',                slug: 'mobile' },
  url_structure:         { label: 'URL Structure',         slug: 'url-structure' },
  internationalization:  { label: 'Internationalization',  slug: 'internationalization' },
  eeat:                  { label: 'E-E-A-T',               slug: 'eeat' },
  duplicate_content:     { label: 'Duplicate Content',     slug: 'duplicate-content' },
  geo:                   { label: 'GEO (AI Search)',       slug: 'geo-ai-search' },
  agent_readiness:       { label: 'Agent Readiness',      slug: 'agent-readiness' },
  ads:                   { label: 'Ads & AdSense',         slug: 'ads-adsense' },
  analytics:             { label: 'Analytics & Tracking',  slug: 'analytics-tracking' },
  bing:                  { label: 'Bing & Copilot',        slug: 'bing-copilot' },
};

// Rules come from the backend manifest, so the landing docs cannot drift from it.
function loadRulesFromManifest() {
  const goDir = path.join(__dirname, '..', 'internal');
  const categorySource = fs.readFileSync(path.join(goDir, 'domain', 'valueobject', 'category.go'), 'utf8');
  const categoryValues = {};
  for (const match of categorySource.matchAll(/(Category\w+)\s+Category\s*=\s*"([^"]+)"/g)) {
    categoryValues[match[1]] = match[2];
  }
  const manifestSource = fs.readFileSync(path.join(goDir, 'infrastructure', 'analyzer', 'rule_manifest.go'), 'utf8');
  const rules = [];
  const pattern = /\{Key:\s*"([^"]+)",\s*Category:\s*valueobject\.(\w+),\s*Label:\s*"((?:[^"\\]|\\.)*)",\s*Severity:\s*"([^"]+)"\}/g;
  for (const match of manifestSource.matchAll(pattern)) {
    const category = categoryValues[match[2]];
    if (!category) throw new Error(`Unknown category constant ${match[2]} for rule ${match[1]}`);
    rules.push({ key: match[1], category, label: JSON.parse(`"${match[3]}"`), severity: match[4] });
  }
  if (rules.length === 0) throw new Error('No rules parsed from rule_manifest.go');
  return rules;
}

const RULES = loadRulesFromManifest();

function escapeHtml(text) {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

const OG_IMAGE_URL = 'https://raw.githubusercontent.com/henosch/google-console-seo-geo/master/web/public/screenshots/home.png';
const TWITTER_SITE = '@booltools';
const COPYRIGHT_YEAR = new Date().getFullYear();
const LAST_UPDATED_ISO = new Date().toISOString().split('T')[0];

function getDescription(key, ruleLabel) {
  const source = ruleDescriptionsFromSource[key];
  if (source) {
    return {
      short: source.shortDescription,
      full: source.fullDescription,
      why: source.whyImportant,
      fix: source.howToFix,
      bad: source.badExample,
      good: source.goodExample,
      snippet: source.agentSnippet,
    };
  }
  const label = ruleLabel || key;
  return {
    short: `${label}. This audit rule is part of the Booltools SEO Crawler rule set for optimizing search engine visibility.`,
    full: `This rule verifies that your page follows the "${label}" best practice for search engine optimization and generative engine optimization (GEO). It is checked automatically by the Booltools SEO Crawler.`,
    why: `Following the "${label}" best practice improves your page's visibility in search engines and AI-powered search systems. Failing this check can negatively impact your SEO score.`,
    fix: 'Check each affected URL in the audit report and apply the recommendation provided. See the examples below for guidance.',
    bad: '<!-- See the audit report for specific examples -->',
    good: '<!-- Follow the rule label guidance for correct implementation -->',
    snippet: 'Review the affected URLs in the audit report and apply the fix recommendation.',
  };
}

function groupRulesByCategory() {
  const grouped = {};
  for (const rule of RULES) {
    if (!grouped[rule.category]) grouped[rule.category] = [];
    grouped[rule.category].push(rule);
  }
  return grouped;
}

function buildSidebar(activeCategorySlug, activeRuleKey, docsBase) {
  const grouped = groupRulesByCategory();
  const categoryOrder = Object.keys(CATEGORIES);

  let sidebarHtml = `    <aside class="docs-sidebar">
      <nav aria-label="Documentation navigation">
        <ul>
          <li><a href="${docsBase}/index.html">Overview</a></li>
          <li><a href="${docsBase}/getting-started.html">Getting Started</a></li>
          <li><a href="${docsBase}/web-ui.html">Web UI Guide</a></li>
          <li><a href="${docsBase}/sdk.html">CI/CD SDK</a></li>
          <li>
            <a href="${docsBase}/rules.html">Rules Reference</a>
            <ul class="docs-subnav">`;

  for (const catKey of categoryOrder) {
    const catInfo = CATEGORIES[catKey];
    const isActive = catInfo.slug === activeCategorySlug;
    const activeClass = isActive ? ' class="active"' : '';
    sidebarHtml += `
              <li><a href="${docsBase}/rules/${catInfo.slug}.html"${activeClass}>${catInfo.label}</a>`;

    if (isActive && grouped[catKey]) {
      sidebarHtml += `
                <ul class="docs-subnav-rules">`;
      for (const rule of grouped[catKey]) {
        const ruleActive = rule.key === activeRuleKey ? ' class="active"' : '';
        sidebarHtml += `
                  <li><a href="${docsBase}/rules/${catInfo.slug}/${rule.key}.html"${ruleActive} title="${escapeHtml(rule.label)}">${rule.key}</a></li>`;
      }
      sidebarHtml += `
                </ul>`;
    }

    sidebarHtml += `
              </li>`;
  }

  sidebarHtml += `
            </ul>
          </li>
          <li><a href="${docsBase}/presets.html">Rule Presets</a></li>
          <li><a href="${docsBase}/localhost.html">Localhost Guide</a></li>
          <li><a href="${docsBase}/api.html">API Reference</a></li>
        </ul>
      </nav>
    </aside>`;

  return sidebarHtml;
}

function buildMobileMenu() {
  return `    <button id="docs-menu-toggle" class="docs-menu-toggle" aria-label="Toggle menu">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <line x1="3" y1="12" x2="21" y2="12" />
        <line x1="3" y1="6" x2="21" y2="6" />
        <line x1="3" y1="18" x2="21" y2="18" />
      </svg>
      <span>Menu</span>
    </button>
    <div id="docs-drawer-overlay" class="docs-drawer-overlay"></div>`;
}

function buildMobileScript() {
  return `  <script>
    (function() {
      var toggle = document.getElementById('docs-menu-toggle');
      var sidebar = document.querySelector('.docs-sidebar');
      var overlay = document.getElementById('docs-drawer-overlay');
      function toggleDrawer() {
        var isOpen = sidebar.classList.contains('open');
        sidebar.classList.toggle('open', !isOpen);
        overlay.classList.toggle('visible', !isOpen);
        document.body.style.overflow = !isOpen ? 'hidden' : '';
      }
      toggle.addEventListener('click', toggleDrawer);
      overlay.addEventListener('click', toggleDrawer);
      sidebar.querySelectorAll('a').forEach(function(link) {
        link.addEventListener('click', function() {
          if (sidebar.classList.contains('open')) toggleDrawer();
        });
      });
    })();
  </script>`;
}

function buildFooter() {
  return `  <footer class="docs-footer" role="contentinfo">
    <p>&copy; ${COPYRIGHT_YEAR} Booltools. All rights reserved. Open-source under MIT License.</p>
  </footer>`;
}

function buildCopyScript() {
  return `  <script>
    document.querySelectorAll('.copy-btn').forEach(function(button) {
      button.addEventListener('click', function() {
        var targetId = button.getAttribute('data-snippet-target');
        if (!targetId) return;
        var el = document.getElementById(targetId);
        if (!el) return;
        navigator.clipboard.writeText(el.textContent || '').then(function() {
          var span = button.querySelector('.copy-text');
          if (span) {
            span.textContent = 'Copied!';
            setTimeout(function() { span.textContent = 'Copy'; }, 2000);
          }
        });
      });
    });
  </script>`;
}

function buildPageHead(title, description, canonicalPath, cssPath, jsonLd) {
  const baseUrl = 'https://henosch.github.io/google-console-seo-geo';
  const fullUrl = `${baseUrl}/${canonicalPath}`;
  const fullTitle = `${escapeHtml(title)} — Booltools`;
  const escapedDescription = escapeHtml(description);
  const jsonLdTag = jsonLd ? `\n  <script type="application/ld+json">${JSON.stringify(jsonLd)}</script>` : '';
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>${fullTitle}</title>
  <meta name="description" content="${escapedDescription}" />
  <link rel="canonical" href="${fullUrl}" />
  <meta name="author" content="Booltools" />
  <meta property="og:title" content="${fullTitle}" />
  <meta property="og:description" content="${escapedDescription}" />
  <meta property="og:type" content="article" />
  <meta property="og:url" content="${fullUrl}" />
  <meta property="og:locale" content="en_US" />
  <meta property="og:site_name" content="Booltools SEO Crawler" />
  <meta property="og:image" content="${OG_IMAGE_URL}" />
  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:site" content="${TWITTER_SITE}" />
  <meta name="twitter:title" content="${fullTitle}" />
  <meta name="twitter:description" content="${escapedDescription}" />
  <meta name="twitter:image" content="${OG_IMAGE_URL}" />
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
  <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&display=swap" rel="stylesheet" />
  <link rel="stylesheet" href="${cssPath}" />${jsonLdTag}
</head>`;
}

function buildHeader(backPath) {
  return `<body>
  <header class="docs-header">
    <a href="${backPath}" class="logo"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg> <span>Booltools SEO Crawler</span></a>
    <a href="https://github.com/henosch/google-console-seo-geo" class="back-link" target="_blank" rel="noopener noreferrer">GitHub</a>
  </header>`;
}

function generateCategoryPage(categoryKey) {
  const catInfo = CATEGORIES[categoryKey];
  const grouped = groupRulesByCategory();
  const rules = grouped[categoryKey] || [];
  const title = `${catInfo.label} Rules`;
  const description = `Browse all ${rules.length} ${catInfo.label} audit rules in the Booltools SEO Crawler. Each rule includes severity, description, examples, and an AI-agent fix snippet.`;
  const sidebar = buildSidebar(catInfo.slug, null, '..');

  const baseUrl = 'https://henosch.github.io/google-console-seo-geo';
  const canonicalPath = `docs/rules/${catInfo.slug}.html`;
  const jsonLd = {
    '@context': 'https://schema.org',
    '@type': 'CollectionPage',
    name: title,
    description: description,
    url: `${baseUrl}/${canonicalPath}`,
    isPartOf: { '@type': 'WebSite', name: 'Booltools SEO Crawler', url: baseUrl },
    breadcrumb: {
      '@type': 'BreadcrumbList',
      itemListElement: [
        { '@type': 'ListItem', position: 1, name: 'Rules', item: `${baseUrl}/docs/rules.html` },
        { '@type': 'ListItem', position: 2, name: catInfo.label, item: `${baseUrl}/${canonicalPath}` },
      ],
    },
    dateModified: LAST_UPDATED_ISO,
  };

  let rulesListHtml = '';
  for (const rule of rules) {
    const desc = getDescription(rule.key, rule.label);
    rulesListHtml += `
          <a href="${catInfo.slug}/${rule.key}.html" class="rule-card-link">
            <div class="rule-card">
              <div class="rule-card-header">
                <code>${rule.key}</code>
                <span class="severity-badge sev-${rule.severity}">${rule.severity}</span>
              </div>
              <h2 class="rule-card-title">${escapeHtml(rule.label)}</h2>
              <p>${escapeHtml(desc.short)}</p>
            </div>
          </a>`;
  }

  return `${buildPageHead(title, description, canonicalPath, '../docs.css', jsonLd)}
${buildHeader('../../')}

  <div class="docs-page">
${buildMobileMenu()}

${sidebar}
    <main class="docs-content" role="main">
      <nav class="breadcrumb" aria-label="Breadcrumb">
        <a href="../rules.html">Rules</a>
        <span class="sep">/</span>
        <span>${catInfo.label}</span>
      </nav>

      <h1>${catInfo.label}</h1>
      <p>${rules.length} audit rules in this category. Click any rule to see the full description, examples, and an AI-agent fix snippet.</p>
      <time datetime="${LAST_UPDATED_ISO}" class="freshness-date">Last updated: ${LAST_UPDATED_ISO}</time>

      <div class="rules-grid">${rulesListHtml}
      </div>
    </main>
  </div>

${buildFooter()}
${buildMobileScript()}
</body>
</html>`;
}

function generateRulePage(rule, categoryKey) {
  const catInfo = CATEGORIES[categoryKey];
  const grouped = groupRulesByCategory();
  const rulesInCategory = grouped[categoryKey] || [];
  const currentIndex = rulesInCategory.findIndex(r => r.key === rule.key);
  const previousRule = currentIndex > 0 ? rulesInCategory[currentIndex - 1] : null;
  const nextRule = currentIndex < rulesInCategory.length - 1 ? rulesInCategory[currentIndex + 1] : null;

  const desc = getDescription(rule.key, rule.label);
  const title = escapeHtml(rule.label);
  const description = `${escapeHtml(desc.short)} Learn what this rule checks, why it matters, and how to fix it with examples and an AI-agent snippet.`;
  const sidebar = buildSidebar(catInfo.slug, rule.key, '../..');

  const baseUrl = 'https://henosch.github.io/google-console-seo-geo';
  const canonicalPath = `docs/rules/${catInfo.slug}/${rule.key}.html`;
  const jsonLd = {
    '@context': 'https://schema.org',
    '@type': 'TechArticle',
    headline: rule.label,
    description: desc.short,
    url: `${baseUrl}/${canonicalPath}`,
    author: { '@type': 'Organization', name: 'Booltools' },
    publisher: { '@type': 'Organization', name: 'Booltools' },
    dateModified: LAST_UPDATED_ISO,
    isPartOf: { '@type': 'WebSite', name: 'Booltools SEO Crawler', url: baseUrl },
    breadcrumb: {
      '@type': 'BreadcrumbList',
      itemListElement: [
        { '@type': 'ListItem', position: 1, name: 'Rules', item: `${baseUrl}/docs/rules.html` },
        { '@type': 'ListItem', position: 2, name: catInfo.label, item: `${baseUrl}/docs/rules/${catInfo.slug}.html` },
        { '@type': 'ListItem', position: 3, name: rule.label, item: `${baseUrl}/${canonicalPath}` },
      ],
    },
  };

  let prevNextHtml = '';
  if (previousRule || nextRule) {
    prevNextHtml = `
      <nav class="rule-nav" aria-label="Rule navigation">
        <div class="nav-links-row">`;
    if (previousRule) {
      prevNextHtml += `
          <a href="${previousRule.key}.html" class="nav-prev">&larr; ${escapeHtml(previousRule.label)}</a>`;
    }
    if (nextRule) {
      prevNextHtml += `
          <a href="${nextRule.key}.html" class="nav-next">${escapeHtml(nextRule.label)} &rarr;</a>`;
    }
    prevNextHtml += `
        </div>
      </nav>`;
  }

  return `${buildPageHead(title, description, canonicalPath, '../../docs.css', jsonLd)}
${buildHeader('../../../')}

  <div class="docs-page">
${buildMobileMenu()}

${sidebar}
    <main class="docs-content" role="main">
      <article>
      <nav class="breadcrumb" aria-label="Breadcrumb">
        <a href="../../rules.html">Rules</a>
        <span class="sep">/</span>
        <a href="../${catInfo.slug}.html">${catInfo.label}</a>
        <span class="sep">/</span>
        <span>${escapeHtml(rule.label)}</span>
      </nav>

      <div class="rule-title-row">
        <h1>${escapeHtml(rule.label)}</h1>
        <span class="severity-badge sev-${rule.severity}">${rule.severity}</span>
      </div>

      <p class="rule-key-display"><code>${rule.key}</code></p>
      <time datetime="${LAST_UPDATED_ISO}" class="freshness-date">Last updated: ${LAST_UPDATED_ISO}</time>

      <p class="short-desc">${escapeHtml(desc.short)}</p>

      <h2>What does this rule check?</h2>
      <p>${escapeHtml(desc.full)}</p>

      <h2>Why is this important?</h2>
      <p>${escapeHtml(desc.why)}</p>

      <h2>How to fix</h2>
      <p>${escapeHtml(desc.fix)}</p>

      <h2>Examples</h2>
      <div class="example-grid">
        <div class="example-card example-bad">
          <div class="example-label">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>
            Incorrect
          </div>
          <pre><code>${escapeHtml(desc.bad)}</code></pre>
        </div>
        <div class="example-card example-good">
          <div class="example-label">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="20 6 9 17 4 12"/></svg>
            Correct
          </div>
          <pre><code>${escapeHtml(desc.good)}</code></pre>
        </div>
      </div>

      <h2>Agent fix snippet</h2>
      <p>Copy this snippet and paste it into your AI coding agent to fix this issue automatically.</p>
      <div class="snippet-container">
        <button class="copy-btn" data-snippet-target="agent-snippet" aria-label="Copy snippet">
          <svg class="copy-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>
          <span class="copy-text">Copy</span>
        </button>
        <pre id="agent-snippet"><code>${escapeHtml(desc.snippet)}</code></pre>
      </div>
${prevNextHtml}
      </article>
    </main>
  </div>

${buildFooter()}
${buildMobileScript()}
${buildCopyScript()}
</body>
</html>`;
}

function main() {
  const docsDir = path.join(__dirname, 'docs');
  const rulesDir = path.join(docsDir, 'rules');

  fs.mkdirSync(rulesDir, { recursive: true });

  const grouped = groupRulesByCategory();
  let categoryCount = 0;
  let ruleCount = 0;

  for (const [categoryKey, catInfo] of Object.entries(CATEGORIES)) {
    const categorySlugDir = path.join(rulesDir, catInfo.slug);
    fs.mkdirSync(categorySlugDir, { recursive: true });

    const categoryHtml = generateCategoryPage(categoryKey);
    fs.writeFileSync(path.join(rulesDir, `${catInfo.slug}.html`), categoryHtml);
    categoryCount++;

    const rules = grouped[categoryKey] || [];
    for (const rule of rules) {
      const ruleHtml = generateRulePage(rule, categoryKey);
      fs.writeFileSync(path.join(categorySlugDir, `${rule.key}.html`), ruleHtml);
      ruleCount++;
    }
  }

  console.log(`Generated ${categoryCount} category pages and ${ruleCount} rule pages.`);
}

main();
