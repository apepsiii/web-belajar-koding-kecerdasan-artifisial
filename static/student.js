(() => {
  const state = {
    student: null,
    progress: null,
    materials: [],
    activeMaterialId: null,
    attempts: [],
    categories: [],
    quiz: null, // { mode, category, questions, answers: {}, index: 0, startTime, timerId, remainingSec }
  };

  const $ = (id) => document.getElementById(id);

  function esc(str) {
    const div = document.createElement('div');
    div.textContent = str == null ? '' : String(str);
    return div.innerHTML;
  }

  async function api(url, opts = {}) {
    const res = await fetch(url, {
      headers: { 'Content-Type': 'application/json', ...(opts.headers || {}) },
      ...opts,
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      const err = new Error(data.error || 'Terjadi kesalahan');
      err.status = res.status;
      throw err;
    }
    return data;
  }

  function showTab(tabName) {
    $('quizRunner').classList.add('hidden');
    $('quizResultView').classList.add('hidden');
    document.querySelectorAll('.tab-btn').forEach((b) => {
      b.classList.toggle('active', b.dataset.tab === tabName);
    });
    document.querySelectorAll('.tab-panel').forEach((p) => {
      p.classList.toggle('hidden', p.id !== `tab-${tabName}`);
    });
  }

  function renderProgress() {
    const p = state.progress || {};
    const mDone = p.completed_materials || 0;
    const mTotal = p.total_materials || 0;
    const mPct = p.material_percent || 0;
    $('statMaterialText').textContent = `${mDone} / ${mTotal} Bab`;
    $('statMaterialBar').style.width = `${mPct}%`;
    $('statMaterialPct').textContent = `${mPct}% selesai dipelajari`;

    const qDone = p.practiced_unique_count || 0;
    const qTotal = p.total_questions_bank || 0;
    const qPct = p.practice_percent || 0;
    $('statPracticeText').textContent = `${qDone} / ${qTotal} Soal`;
    $('statPracticeBar').style.width = `${qPct}%`;
    $('statPracticePct').textContent = `${qPct}% bank soal dieksplorasi`;

    if ((p.total_attempts || 0) === 0) {
      $('statBestScore').textContent = '-';
      $('statAttemptMeta').textContent = 'Belum ada riwayat nilai';
    } else {
      $('statBestScore').textContent = `${p.last_score}`;
      $('statAttemptMeta').textContent = `Terbaik Try Out: ${p.best_tryout_score || '-'} · Total ${p.total_attempts} sesi`;
    }
  }

  function renderMaterials() {
    const list = $('chapterList');
    list.innerHTML = '';
    if (!state.materials.length) {
      list.innerHTML = '<div class="card muted">Belum ada materi ajar.</div>';
      return;
    }
    if (!state.activeMaterialId || !state.materials.some((m) => m.id === state.activeMaterialId)) {
      state.activeMaterialId = state.materials[0].id;
    }

    state.materials.forEach((m) => {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `chapter-item ${m.id === state.activeMaterialId ? 'active' : ''}`;
      btn.innerHTML = `
        <div class="row-between" style="margin-bottom:4px;">
          <span class="badge badge-primary">${esc(m.category)}</span>
          ${m.completed ? '<span class="badge badge-success">Selesai</span>' : '<span class="badge">Belum</span>'}
        </div>
        <div style="font-weight:600;font-size:0.92rem;color:var(--text);">${esc(m.title)}</div>
      `;
      btn.addEventListener('click', () => {
        state.activeMaterialId = m.id;
        renderMaterials();
      });
      list.appendChild(btn);
    });

    const active = state.materials.find((m) => m.id === state.activeMaterialId);
    if (active) {
      $('matCategory').textContent = active.category;
      $('matTitle').textContent = active.title;
      $('matSummary').textContent = active.summary;
      $('matContent').innerHTML = active.content_html;
      const toggleBtn = $('btnToggleComplete');
      if (active.completed) {
        toggleBtn.textContent = 'Selesai Dipelajari ✓';
        toggleBtn.className = 'btn btn-success btn-sm';
      } else {
        toggleBtn.textContent = 'Tandai Sudah Dipelajari';
        toggleBtn.className = 'btn btn-outline btn-sm';
      }
    }
  }

  function renderCategories() {
    const sel = $('latCategory');
    const prev = sel.value || 'Semua';
    sel.innerHTML = '<option value="Semua">Semua Topik (Campuran)</option>';
    state.categories.forEach((c) => {
      const opt = document.createElement('option');
      opt.value = c.name;
      opt.textContent = `${c.name} (${c.count} soal)`;
      sel.appendChild(opt);
    });
    sel.value = prev;
  }

  function renderHistory() {
    const body = $('historyBody');
    body.innerHTML = '';
    if (!state.attempts.length) {
      body.innerHTML = '<tr><td colspan="6" class="muted">Belum ada riwayat latihan atau try out.</td></tr>';
      return;
    }
    state.attempts.forEach((a) => {
      const tr = document.createElement('tr');
      const modeBadge = a.mode === 'tryout'
        ? '<span class="badge badge-warn">Try Out</span>'
        : '<span class="badge badge-primary">Latihan</span>';
      tr.innerHTML = `
        <td>${esc(a.created_at)}</td>
        <td>${modeBadge}</td>
        <td>${esc(a.category)}</td>
        <td>${a.correct_count} / ${a.total_questions}</td>
        <td><strong>${a.score}</strong></td>
        <td><button class="btn btn-outline btn-sm" type="button">Detail</button></td>
      `;
      tr.querySelector('button').addEventListener('click', () => loadAttemptDetail(a.id));
      body.appendChild(tr);
    });
  }

  async function loadDashboard() {
    try {
      const data = await api('/api/student/me');
      state.student = data.student;
      state.progress = data.progress;
      state.materials = data.materials || [];
      state.attempts = data.attempts || [];
      state.categories = data.categories || [];

      $('gateView').classList.add('hidden');
      $('appView').classList.remove('hidden');
      $('studentBadge').textContent = `${state.student.name} · ${state.student.class_name}`;
      $('studentBadge').classList.remove('hidden');
      $('btnLogoutStudent').classList.remove('hidden');

      renderProgress();
      renderMaterials();
      renderCategories();
      renderHistory();
      if (typeof window.renderKisiKisi === 'function') {
        window.renderKisiKisi($('kisiKisiTabRoot'), {
          standalone: false,
          onReadMaterial: openMaterialCategory,
          onPracticeTopic: (category) => {
            showTab('latihan');
            const sel = $('latCategory');
            if ([...sel.options].some((o) => o.value === category)) {
              sel.value = category;
            }
          },
        });
      }
    } catch (err) {
      $('gateView').classList.remove('hidden');
      $('appView').classList.add('hidden');
      $('studentBadge').classList.add('hidden');
      $('btnLogoutStudent').classList.add('hidden');
      if (err.status !== 401) {
        $('gateError').textContent = err.message || 'Gagal terhubung ke server.';
        $('gateError').classList.remove('hidden');
      }
    }
  }

  function stopQuizTimer() {
    if (state.quiz && state.quiz.timerId) {
      clearInterval(state.quiz.timerId);
      state.quiz.timerId = null;
    }
  }

  function formatDuration(sec) {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  }

  function renderActiveQuestion() {
    const qz = state.quiz;
    if (!qz) return;
    const total = qz.questions.length;
    const item = qz.questions[qz.index];

    $('quizModeBadge').textContent = qz.mode === 'tryout' ? 'Try Out' : 'Latihan Soal';
    $('quizProgressLabel').textContent = `Soal ${qz.index + 1} dari ${total}`;

    const dots = $('quizDots');
    dots.innerHTML = '';
    qz.questions.forEach((q, idx) => {
      const b = document.createElement('button');
      b.type = 'button';
      const isAns = Boolean(qz.answers[q.id]);
      b.className = `dot-btn ${idx === qz.index ? 'current' : isAns ? 'answered' : ''}`;
      b.textContent = String(idx + 1);
      b.addEventListener('click', () => {
        qz.index = idx;
        renderActiveQuestion();
      });
      dots.appendChild(b);
    });

    const altTag = item.is_alternative ? ' · Soal Alternatif' : '';
    $('qMeta').textContent = `${item.category} · ${item.difficulty}${altTag}`;

    if (item.stimulus && item.stimulus.trim() !== '') {
      $('qStimulus').textContent = item.stimulus;
      $('qStimulus').classList.remove('hidden');
    } else {
      $('qStimulus').classList.add('hidden');
    }
    $('qText').textContent = `${qz.index + 1}. ${item.question_text}`;

    const optsWrap = $('qOptions');
    optsWrap.innerHTML = '';
    const opts = [
      ['A', item.option_a],
      ['B', item.option_b],
      ['C', item.option_c],
      ['D', item.option_d],
      ['E', item.option_e],
    ];
    const chosen = qz.answers[item.id] || '';
    opts.forEach(([key, text]) => {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `option-btn ${chosen === key ? 'selected' : ''}`;
      btn.innerHTML = `<span class="option-key">${key}</span><span>${esc(text)}</span>`;
      btn.addEventListener('click', () => {
        qz.answers[item.id] = key;
        renderActiveQuestion();
      });
      optsWrap.appendChild(btn);
    });

    $('btnPrevQ').disabled = qz.index === 0;
    $('btnNextQ').disabled = qz.index === total - 1;
  }

  async function startQuiz(mode, category, count, onlyAlt) {
    const params = new URLSearchParams({
      mode,
      category,
      count: String(count),
      only_alternative: onlyAlt ? 'true' : 'false',
    });
    const data = await api(`/api/quiz/start?${params.toString()}`);
    if (!data.questions || !data.questions.length) {
      alert('Belum ada soal yang cocok dengan filter tersebut.');
      return;
    }

    stopQuizTimer();
    const timerMins = mode === 'tryout' ? (count >= 50 ? 90 : count >= 30 ? 60 : 45) : 0;
    state.quiz = {
      mode,
      category,
      questions: data.questions,
      answers: {},
      index: 0,
      startTime: Date.now(),
      remainingSec: timerMins * 60,
      timerId: null,
    };

    document.querySelectorAll('.tab-panel').forEach((p) => p.classList.add('hidden'));
    $('quizResultView').classList.add('hidden');
    $('quizRunner').classList.remove('hidden');

    if (timerMins > 0) {
      $('quizTimer').classList.remove('hidden');
      $('quizTimer').textContent = `Sisa Waktu: ${formatDuration(state.quiz.remainingSec)}`;
      state.quiz.timerId = setInterval(() => {
        state.quiz.remainingSec -= 1;
        $('quizTimer').textContent = `Sisa Waktu: ${formatDuration(Math.max(0, state.quiz.remainingSec))}`;
        if (state.quiz.remainingSec <= 0) {
          submitCurrentQuiz(true);
        }
      }, 1000);
    } else {
      $('quizTimer').classList.add('hidden');
    }

    renderActiveQuestion();
  }

  function openMaterialCategory(category) {
    const match = state.materials.find((m) => m.category === category);
    if (match) {
      state.activeMaterialId = match.id;
      renderMaterials();
    }
    showTab('materi');
  }

  function renderResultView(attempt, results) {
    stopQuizTimer();
    state.quiz = null;
    document.querySelectorAll('.tab-panel').forEach((p) => p.classList.add('hidden'));
    $('quizRunner').classList.add('hidden');
    $('quizResultView').classList.remove('hidden');

    $('resModeBadge').textContent = attempt.mode === 'tryout' ? 'Hasil Try Out' : 'Hasil Latihan';
    $('resScore').textContent = `${attempt.score}`;
    $('resSummary').textContent = `Benar ${attempt.correct_count} dari ${attempt.total_questions} soal · Topik: ${attempt.category}`;

    let resFilter = 'all';
    const filterBar = $('resFilters');
    const wrongCount = results.filter((r) => !r.is_correct).length;
    const rightCount = results.length - wrongCount;

    function paintFilters() {
      if (!filterBar) return;
      filterBar.innerHTML = '';
      [
        ['all', `Semua (${results.length})`],
        ['wrong', `Perlu Dipelajari (${wrongCount})`],
        ['right', `Sudah Benar (${rightCount})`],
      ].forEach(([key, label]) => {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `btn btn-sm ${resFilter === key ? 'btn-primary' : 'btn-outline'}`;
        b.textContent = label;
        b.addEventListener('click', () => {
          resFilter = key;
          paintFilters();
          paintCards();
        });
        filterBar.appendChild(b);
      });
    }

    const container = $('resDetails');
    function paintCards() {
      container.innerHTML = '';
      const filtered = results.filter((r) => {
        if (resFilter === 'wrong') return !r.is_correct;
        if (resFilter === 'right') return r.is_correct;
        return true;
      });
      if (!filtered.length) {
        container.innerHTML = '<div class="card muted">Tidak ada butir soal pada filter ini.</div>';
        return;
      }

      filtered.forEach((r) => {
        const card = document.createElement('div');
        card.className = 'card';
        const badge = r.is_correct
          ? '<span class="badge badge-success">Benar ✓</span>'
          : '<span class="badge badge-danger">Salah ✕</span>';
        const chosenText = r.selected_option
          ? `Jawaban Anda: ${r.selected_option}`
          : 'Tidak dijawab pada sesi ini';

        const opts = [
          ['A', r.option_a],
          ['B', r.option_b],
          ['C', r.option_c],
          ['D', r.option_d],
          ['E', r.option_e],
        ];
        const optsHtml = opts
          .map(([k, txt]) => {
            const isPicked = r.selected_option === k;
            const cls = isPicked
              ? (r.is_correct ? 'review-opt review-opt-right' : 'review-opt review-opt-wrong')
              : 'review-opt';
            const tag = isPicked
              ? `<span class="badge ${r.is_correct ? 'badge-success' : 'badge-danger'}" style="margin-left:auto;">Pilihan Anda</span>`
              : '';
            return `<div class="${cls}"><span class="review-opt-key">${k}</span><span>${esc(txt)}</span>${tag}</div>`;
          })
          .join('');

        const guideTitle = r.is_correct
          ? 'Konsep Tepat!'
          : 'Arahan Pemahaman (Coba Telusuri Lagi)';
        const guideCls = r.is_correct ? 'callout callout-success' : 'callout callout-warn';

        card.innerHTML = `
          <div class="row-between" style="margin-bottom:10px;">
            <span class="badge badge-primary">${esc(r.category)}</span>
            <div style="display:flex;gap:8px;align-items:center;">
              <span class="muted" style="font-size:0.82rem;">${esc(chosenText)}</span>
              ${badge}
            </div>
          </div>
          ${r.stimulus ? `<div class="stimulus-box">${esc(r.stimulus)}</div>` : ''}
          <div style="font-weight:600;margin-bottom:10px;">${r.number}. ${esc(r.question_text)}</div>
          <div class="review-options">${optsHtml}</div>
          <div class="${guideCls}" style="margin-top:12px;margin-bottom:0;">
            <div style="font-weight:700;margin-bottom:4px;">${guideTitle}</div>
            <div>${esc(r.explanation || '')}</div>
            ${
              !r.is_correct
                ? `<div style="margin-top:10px;"><button type="button" class="btn btn-outline btn-sm res-open-mat">Buka Materi ${esc(r.category)}</button></div>`
                : ''
            }
          </div>
        `;
        const matBtn = card.querySelector('.res-open-mat');
        if (matBtn) {
          matBtn.addEventListener('click', () => openMaterialCategory(r.category));
        }
        container.appendChild(card);
      });
    }

    paintFilters();
    paintCards();
  }

  async function submitCurrentQuiz(autoSubmit = false) {
    const qz = state.quiz;
    if (!qz) return;
    const answeredCount = Object.keys(qz.answers).length;
    if (!autoSubmit && answeredCount < qz.questions.length) {
      const ok = confirm(`Anda baru menjawab ${answeredCount} dari ${qz.questions.length} soal. Tetap kumpulkan sekarang?`);
      if (!ok) return;
    }

    const duration = Math.round((Date.now() - qz.startTime) / 1000);
    const payload = {
      mode: qz.mode,
      category: qz.category,
      duration_seconds: duration,
      answers: qz.questions.map((q) => ({
        question_id: q.id,
        selected_option: qz.answers[q.id] || '',
      })),
    };

    const data = await api('/api/quiz/submit', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
    renderResultView(data.attempt, data.results || []);
    await loadDashboardKeepView();
  }

  async function loadDashboardKeepView() {
    const data = await api('/api/student/me');
    state.progress = data.progress;
    state.attempts = data.attempts || [];
    renderProgress();
    renderHistory();
  }

  async function loadAttemptDetail(id) {
    const data = await api(`/api/attempts/${id}`);
    renderResultView(data.attempt, data.results || []);
  }

  // Event listeners
  $('gateForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    $('gateError').classList.add('hidden');
    const submitBtn = $('gateForm').querySelector('button[type="submit"]');
    if (submitBtn) {
      submitBtn.disabled = true;
      submitBtn.textContent = 'Memasuki Portal...';
    }
    try {
      await api('/api/student/enter', {
        method: 'POST',
        body: JSON.stringify({
          name: $('studentName').value,
          class_name: $('studentClass').value,
        }),
      });
      await loadDashboard();
    } catch (err) {
      $('gateError').textContent = err.message || 'Gagal masuk ke portal siswa.';
      $('gateError').classList.remove('hidden');
    } finally {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Masuk ke Portal';
      }
    }
  });

  $('btnLogoutStudent').addEventListener('click', async () => {
    stopQuizTimer();
    state.quiz = null;
    state.activeMaterialId = null;
    await api('/api/student/logout', { method: 'POST' });
    state.student = null;
    await loadDashboard();
  });

  document.querySelectorAll('.tab-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (state.quiz) {
        if (!confirm('Keluar dari sesi pengerjaan yang sedang berjalan?')) return;
        stopQuizTimer();
        state.quiz = null;
      }
      showTab(btn.dataset.tab);
    });
  });

  $('btnToggleComplete').addEventListener('click', async () => {
    if (!state.activeMaterialId) return;
    const res = await api(`/api/materials/${state.activeMaterialId}/toggle`, { method: 'POST' });
    state.progress = res.progress;
    const mat = state.materials.find((m) => m.id === state.activeMaterialId);
    if (mat) mat.completed = res.completed;
    renderProgress();
    renderMaterials();
  });

  $('btnStartLatihan').addEventListener('click', () => {
    startQuiz('latihan', $('latCategory').value, Number($('latCount').value), $('latOnlyAlt').checked);
  });

  $('btnStartTryout').addEventListener('click', () => {
    startQuiz('tryout', 'Semua', Number($('toCount').value), false);
  });

  $('btnPrevQ').addEventListener('click', () => {
    if (state.quiz && state.quiz.index > 0) {
      state.quiz.index -= 1;
      renderActiveQuestion();
    }
  });
  $('btnNextQ').addEventListener('click', () => {
    if (state.quiz && state.quiz.index < state.quiz.questions.length - 1) {
      state.quiz.index += 1;
      renderActiveQuestion();
    }
  });
  $('btnCancelQuiz').addEventListener('click', () => {
    if (confirm('Batalkan sesi ini? Jawaban belum disimpan.')) {
      stopQuizTimer();
      state.quiz = null;
      showTab('latihan');
    }
  });
  $('btnSubmitQuiz').addEventListener('click', () => submitCurrentQuiz(false));
  $('btnBackToPractice').addEventListener('click', () => showTab('latihan'));
  $('btnGoToHistory').addEventListener('click', () => showTab('riwayat'));

  loadDashboard();
})();
