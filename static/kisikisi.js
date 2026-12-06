(() => {
  function esc(str) {
    const div = document.createElement('div');
    div.textContent = str == null ? '' : String(str);
    return div.innerHTML;
  }

  function levelBadgeClass(level) {
    if (level === 'HOTS') return 'badge-danger';
    if (level === 'MOTS') return 'badge-warn';
    return 'badge-primary';
  }

  /**
   * Merender halaman/panel kisi-kisi ke dalam elemen target menggunakan data dari /api/kisi-kisi.
   * Mendukung mode standalone (/kisi-kisi) maupun mode tersemat di tab dashboard siswa.
   */
  async function renderKisiKisi(container, options = {}) {
    if (!container) return;
    container.innerHTML = '<div class="card muted">Memuat kisi-kisi pembelajaran &amp; ujian...</div>';

    let data;
    try {
      const res = await fetch('/api/kisi-kisi');
      data = await res.json();
      if (!res.ok) throw new Error(data.error || 'Gagal memuat kisi-kisi');
    } catch (err) {
      container.innerHTML = `<div class="alert alert-error">${esc(err.message || 'Gagal memuat kisi-kisi.')}</div>`;
      return;
    }

    const summary = data.summary || {};
    const topics = data.topics || [];
    let activeTopic = 'Semua';
    let activeLevel = 'Semua';

    container.innerHTML = `
      <div class="card" style="margin-bottom:16px;">
        <div class="row-between" style="margin-bottom:10px;">
          <div>
            <span class="badge badge-primary">Panduan Persiapan Siswa</span>
            <h2 style="margin:6px 0 4px;font-size:1.3rem;">Kisi-Kisi Materi &amp; Soal Koding &amp; AI</h2>
            <p class="muted" style="margin:0;">
              Gunakan kisi-kisi ini sebagai peta belajar sebelum mengerjakan <strong>Latihan Soal</strong> atau <strong>Try Out</strong>. Soal dan kunci jawaban tidak ditampilkan di sini agar latihan tetap objektif.
            </p>
          </div>
          <div style="display:flex;gap:8px;flex-wrap:wrap;" class="no-print">
            <button type="button" class="btn btn-outline btn-sm" id="kkPrintBtn">Cetak / Simpan PDF</button>
            ${options.standalone ? '<a href="/" class="btn btn-primary btn-sm">Masuk &amp; Mulai Latihan</a>' : ''}
          </div>
        </div>

        <div class="kk-summary-grid">
          <div class="kk-mini-stat kk-mini-stat-accent">
            <div class="stat-label">Total Bank Soal</div>
            <div class="kk-mini-val">${summary.total_questions || 0} Soal</div>
            <div class="muted" style="font-size:0.8rem;">${summary.core_questions || 0} Soal Inti · ${summary.alt_questions || 0} Variasi Alternatif</div>
          </div>
          <div class="kk-mini-stat">
            <div class="stat-label">Sebaran Level Kognitif</div>
            <div class="kk-mini-val">${topics.length} Topik Utama</div>
            <div class="muted" style="font-size:0.8rem;">LOTS: ${summary.lots_count || 0} · MOTS: ${summary.mots_count || 0} · HOTS: ${summary.hots_count || 0}</div>
          </div>
          <div class="kk-mini-stat">
            <div class="stat-label">Bentuk &amp; Mode Evaluasi</div>
            <div class="kk-mini-val">Pilihan Ganda A–E</div>
            <div class="muted" style="font-size:0.8rem;">Paket Try Out: 25 / 30 / 50 Soal Acak</div>
          </div>
        </div>
      </div>

      <div class="card no-print" style="margin-bottom:16px;">
        <div class="grid-2">
          <div class="form-group" style="margin-bottom:0;">
            <label class="form-label" for="kkFilterTopic">Filter Topik Materi</label>
            <select id="kkFilterTopic" class="select">
              <option value="Semua">Semua Topik (${topics.length} Topik)</option>
              ${topics.map((t) => `<option value="${esc(t.category)}">${esc(t.category)} (${t.total_count} soal)</option>`).join('')}
            </select>
          </div>
          <div class="form-group" style="margin-bottom:0;">
            <label class="form-label" for="kkFilterLevel">Filter Level Kognitif</label>
            <select id="kkFilterLevel" class="select">
              <option value="Semua">Semua Level (LOTS, MOTS, HOTS)</option>
              <option value="LOTS">LOTS (Pengetahuan &amp; Pemahaman Dasar)</option>
              <option value="MOTS">MOTS (Penerapan Kasus &amp; Tracing)</option>
              <option value="HOTS">HOTS (Analisis Masalah &amp; Evaluasi)</option>
            </select>
          </div>
        </div>
      </div>

      <div id="kkTopicsWrap" class="kk-topic-list"></div>
    `;

    const topicsWrap = container.querySelector('#kkTopicsWrap');
    const topicSelect = container.querySelector('#kkFilterTopic');
    const levelSelect = container.querySelector('#kkFilterLevel');
    const printBtn = container.querySelector('#kkPrintBtn');

    if (printBtn) {
      printBtn.addEventListener('click', () => window.print());
    }

    function paintTopics() {
      const filtered = topics.filter((t) => activeTopic === 'Semua' || t.category === activeTopic);
      topicsWrap.innerHTML = '';

      if (!filtered.length) {
        topicsWrap.innerHTML = '<div class="card muted">Belum ada kisi-kisi untuk filter ini.</div>';
        return;
      }

      filtered.forEach((t) => {
        const indicators = (t.indicators || []).filter(
          (ind) => activeLevel === 'Semua' || ind.level === activeLevel
        );
        if (!indicators.length) return;

        const card = document.createElement('div');
        card.className = 'card';
        card.innerHTML = `
          <div class="row-between" style="margin-bottom:8px;">
            <div>
              <span class="badge badge-primary">${esc(t.chapter_label)}</span>
              <h3 style="margin:6px 0 4px;font-size:1.12rem;">${esc(t.category)}</h3>
            </div>
            <div style="display:flex;gap:6px;flex-wrap:wrap;align-items:center;">
              <span class="badge badge-success">${t.total_count} Soal (${t.core_count} Inti + ${t.alt_count} Alt)</span>
              <span class="badge">LOTS ${t.lots_count} · MOTS ${t.mots_count} · HOTS ${t.hots_count}</span>
            </div>
          </div>
          <p class="muted" style="margin:0 0 12px;">${esc(t.description)}</p>
          <div class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th style="width:76px;">Kode</th>
                  <th style="width:84px;">Level</th>
                  <th>Indikator Kompetensi yang Diujikan</th>
                  <th>Tips Fokus Belajar</th>
                </tr>
              </thead>
              <tbody>
                ${indicators
                  .map(
                    (ind) => `
                  <tr>
                    <td><strong>${esc(ind.code)}</strong></td>
                    <td><span class="badge ${levelBadgeClass(ind.level)}">${esc(ind.level)}</span></td>
                    <td>${esc(ind.competency)}</td>
                    <td class="muted">${esc(ind.focus_tip)}</td>
                  </tr>
                `
                  )
                  .join('')}
              </tbody>
            </table>
          </div>
          ${
            !options.standalone
              ? `
            <div class="no-print" style="display:flex;gap:8px;flex-wrap:wrap;margin-top:12px;">
              <button type="button" class="btn btn-outline btn-sm kk-read-btn">Pelajari Materi Bab Ini</button>
              <button type="button" class="btn btn-primary btn-sm kk-practice-btn">Latihan Soal ${esc(t.category)}</button>
            </div>
          `
              : ''
          }
        `;

        if (!options.standalone) {
          const readBtn = card.querySelector('.kk-read-btn');
          const practiceBtn = card.querySelector('.kk-practice-btn');
          if (readBtn && typeof options.onReadMaterial === 'function') {
            readBtn.addEventListener('click', () => options.onReadMaterial(t.category));
          }
          if (practiceBtn && typeof options.onPracticeTopic === 'function') {
            practiceBtn.addEventListener('click', () => options.onPracticeTopic(t.category));
          }
        }

        topicsWrap.appendChild(card);
      });

      if (!topicsWrap.children.length) {
        topicsWrap.innerHTML = '<div class="card muted">Tidak ada indikator dengan level kognitif yang dipilih pada topik ini.</div>';
      }
    }

    topicSelect.addEventListener('change', (e) => {
      activeTopic = e.target.value;
      paintTopics();
    });
    levelSelect.addEventListener('change', (e) => {
      activeLevel = e.target.value;
      paintTopics();
    });

    paintTopics();
  }

  window.renderKisiKisi = renderKisiKisi;
})();
