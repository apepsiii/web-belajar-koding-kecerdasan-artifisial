(() => {
  const state = {
    questions: [],
    materials: [],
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

  function showAdminTab(name) {
    document.querySelectorAll('#adminTabs .tab-btn').forEach((b) => {
      b.classList.toggle('active', b.dataset.tab === name);
    });
    document.querySelectorAll('.admin-panel').forEach((p) => {
      p.classList.toggle('hidden', p.id !== `adtab-${name}`);
    });
  }

  async function loadQuestions() {
    const params = new URLSearchParams({
      category: $('filterQCategory').value,
      q: $('searchQText').value,
    });
    const data = await api(`/api/admin/questions?${params.toString()}`);
    state.questions = data.questions || [];
    $('questionCountLabel').textContent = `Menampilkan ${state.questions.length} soal`;
    const body = $('adminQuestionsBody');
    body.innerHTML = '';

    state.questions.forEach((q) => {
      const tr = document.createElement('tr');
      const altBadge = q.is_alternative ? '<span class="badge badge-warn">Alternatif</span>' : '';
      tr.innerHTML = `
        <td>#${q.id}</td>
        <td>
          <div class="badge badge-primary" style="margin-bottom:4px;">${esc(q.category)}</div><br/>
          <span class="badge">${esc(q.difficulty)}</span> ${altBadge}
        </td>
        <td>${esc(q.question_text)}</td>
        <td><strong>${esc(q.correct_option)}</strong></td>
        <td style="white-space:nowrap;">
          <button class="btn btn-outline btn-sm btn-edit" type="button">Edit</button>
          <button class="btn btn-danger btn-sm btn-del" type="button">Hapus</button>
        </td>
      `;
      tr.querySelector('.btn-edit').addEventListener('click', () => openQuestionModal(q));
      tr.querySelector('.btn-del').addEventListener('click', () => deleteQuestion(q.id));
      body.appendChild(tr);
    });
  }

  async function loadMaterials() {
    const data = await api('/api/admin/materials');
    state.materials = data.materials || [];
    const body = $('adminMaterialsBody');
    body.innerHTML = '';
    state.materials.forEach((m) => {
      const tr = document.createElement('tr');
      tr.innerHTML = `
        <td>${m.chapter_order}</td>
        <td><span class="badge badge-primary">${esc(m.category)}</span></td>
        <td><strong>${esc(m.title)}</strong><div class="muted" style="font-size:0.82rem;">${esc(m.summary)}</div></td>
        <td style="white-space:nowrap;">
          <button class="btn btn-outline btn-sm btn-edit" type="button">Edit</button>
          <button class="btn btn-danger btn-sm btn-del" type="button">Hapus</button>
        </td>
      `;
      tr.querySelector('.btn-edit').addEventListener('click', () => openMaterialModal(m));
      tr.querySelector('.btn-del').addEventListener('click', () => deleteMaterial(m.id));
      body.appendChild(tr);
    });
  }

  async function loadStudents() {
    const cls = $('filterStudentClass').value;
    const data = await api(`/api/admin/students?class_name=${encodeURIComponent(cls)}`);
    const sBody = $('adminStudentsBody');
    sBody.innerHTML = '';
    const students = data.students || [];
    if (!students.length) {
      sBody.innerHTML = '<tr><td colspan="6" class="muted">Belum ada siswa yang masuk.</td></tr>';
    } else {
      students.forEach(({ student, progress }) => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
          <td><strong>${esc(student.name)}</strong></td>
          <td>${esc(student.class_name)}</td>
          <td>${progress.completed_materials}/${progress.total_materials} (${progress.material_percent}%)</td>
          <td>${progress.practiced_unique_count}/${progress.total_questions_bank} (${progress.practice_percent}%)</td>
          <td>${progress.total_attempts}</td>
          <td><strong>${progress.best_tryout_score || '-'}</strong></td>
        `;
        sBody.appendChild(tr);
      });
    }

    const aBody = $('adminAttemptsBody');
    aBody.innerHTML = '';
    const attempts = data.attempts || [];
    if (!attempts.length) {
      aBody.innerHTML = '<tr><td colspan="7" class="muted">Belum ada riwayat pengerjaan.</td></tr>';
    } else {
      attempts.forEach((a) => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
          <td>${esc(a.created_at)}</td>
          <td>${esc(a.student_name)}</td>
          <td>${esc(a.class_name)}</td>
          <td>${esc(a.mode)}</td>
          <td>${esc(a.category)}</td>
          <td>${a.correct_count} / ${a.total_questions}</td>
          <td><strong>${a.score}</strong></td>
        `;
        aBody.appendChild(tr);
      });
    }
  }

  function openQuestionModal(q = null) {
    $('qModalTitle').textContent = q ? `Edit Soal #${q.id}` : 'Tambah Soal Baru';
    $('qId').value = q ? q.id : '';
    $('qCategory').value = q ? q.category : 'Computational Thinking';
    $('qDifficulty').value = q ? q.difficulty : 'LOTS';
    $('qIsAlt').checked = q ? Boolean(q.is_alternative) : false;
    $('qStimulus').value = q ? q.stimulus : '';
    $('qQuestionText').value = q ? q.question_text : '';
    $('qOptA').value = q ? q.option_a : '';
    $('qOptB').value = q ? q.option_b : '';
    $('qOptC').value = q ? q.option_c : '';
    $('qOptD').value = q ? q.option_d : '';
    $('qOptE').value = q ? q.option_e : '';
    $('qCorrect').value = q ? q.correct_option : 'A';
    $('qExplanation').value = q ? (q.explanation || '') : '';
    $('questionModal').classList.remove('hidden');
  }

  function closeQuestionModal() {
    $('questionModal').classList.add('hidden');
  }

  async function deleteQuestion(id) {
    if (!confirm(`Hapus soal #${id}?`)) return;
    await api(`/api/admin/questions/${id}`, { method: 'DELETE' });
    await loadQuestions();
  }

  function openMaterialModal(m = null) {
    $('mModalTitle').textContent = m ? `Edit Materi #${m.id}` : 'Tambah Materi Baru';
    $('mId').value = m ? m.id : '';
    $('mOrder').value = m ? m.chapter_order : (state.materials.length + 1);
    $('mCategory').value = m ? m.category : '';
    $('mTitle').value = m ? m.title : '';
    $('mSummary').value = m ? m.summary : '';
    $('mContent').value = m ? m.content_html : '';
    $('materialModal').classList.remove('hidden');
  }

  function closeMaterialModal() {
    $('materialModal').classList.add('hidden');
  }

  async function deleteMaterial(id) {
    if (!confirm(`Hapus materi #${id}?`)) return;
    await api(`/api/admin/materials/${id}`, { method: 'DELETE' });
    await loadMaterials();
  }

  async function initAdmin() {
    try {
      const me = await api('/api/admin/me');
      $('adminLoginView').classList.add('hidden');
      $('adminAppView').classList.remove('hidden');
      $('adminUserBadge').textContent = `Admin: ${me.username}`;
      $('adminUserBadge').classList.remove('hidden');
      $('btnAdminLogout').classList.remove('hidden');
      await Promise.all([loadQuestions(), loadMaterials(), loadStudents()]);
    } catch {
      $('adminLoginView').classList.remove('hidden');
      $('adminAppView').classList.add('hidden');
      $('adminUserBadge').classList.add('hidden');
      $('btnAdminLogout').classList.add('hidden');
    }
  }

  $('adminLoginForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    $('adminLoginError').classList.add('hidden');
    try {
      await api('/api/admin/login', {
        method: 'POST',
        body: JSON.stringify({
          username: $('adminUser').value,
          password: $('adminPass').value,
        }),
      });
      await initAdmin();
    } catch (err) {
      $('adminLoginError').textContent = err.message;
      $('adminLoginError').classList.remove('hidden');
    }
  });

  $('btnAdminLogout').addEventListener('click', async () => {
    await api('/api/admin/logout', { method: 'POST' });
    await initAdmin();
  });

  document.querySelectorAll('#adminTabs .tab-btn').forEach((b) => {
    b.addEventListener('click', () => {
      showAdminTab(b.dataset.tab);
      if (b.dataset.tab === 'siswa') loadStudents();
    });
  });

  $('filterQCategory').addEventListener('change', loadQuestions);
  $('searchQText').addEventListener('input', loadQuestions);
  $('filterStudentClass').addEventListener('change', loadStudents);

  $('btnNewQuestion').addEventListener('click', () => openQuestionModal(null));
  $('btnCloseQModal').addEventListener('click', closeQuestionModal);
  $('btnCancelQModal').addEventListener('click', closeQuestionModal);

  $('questionForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = $('qId').value;
    const payload = {
      category: $('qCategory').value,
      difficulty: $('qDifficulty').value,
      is_alternative: $('qIsAlt').checked,
      stimulus: $('qStimulus').value,
      question_text: $('qQuestionText').value,
      option_a: $('qOptA').value,
      option_b: $('qOptB').value,
      option_c: $('qOptC').value,
      option_d: $('qOptD').value,
      option_e: $('qOptE').value,
      correct_option: $('qCorrect').value,
      explanation: $('qExplanation').value,
    };
    if (id) {
      await api(`/api/admin/questions/${id}`, { method: 'PUT', body: JSON.stringify(payload) });
    } else {
      await api('/api/admin/questions', { method: 'POST', body: JSON.stringify(payload) });
    }
    closeQuestionModal();
    await loadQuestions();
  });

  $('btnNewMaterial').addEventListener('click', () => openMaterialModal(null));
  $('btnCloseMModal').addEventListener('click', closeMaterialModal);
  $('btnCancelMModal').addEventListener('click', closeMaterialModal);

  $('materialForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = $('mId').value;
    const payload = {
      chapter_order: Number($('mOrder').value),
      category: $('mCategory').value,
      title: $('mTitle').value,
      summary: $('mSummary').value,
      content_html: $('mContent').value,
    };
    if (id) {
      await api(`/api/admin/materials/${id}`, { method: 'PUT', body: JSON.stringify(payload) });
    } else {
      await api('/api/admin/materials', { method: 'POST', body: JSON.stringify(payload) });
    }
    closeMaterialModal();
    await loadMaterials();
  });

  initAdmin();
})();
