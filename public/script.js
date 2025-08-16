const API = '/api/tasks';

const els = {
  title: document.getElementById('title'),
  notes: document.getElementById('notes'),
  add: document.getElementById('addBtn'),
  list: document.getElementById('list'),
  total: document.getElementById('total'),
  done: document.getElementById('done'),
  todo: document.getElementById('todo'),
  filter: document.getElementById('filter'),
  sort: document.getElementById('sort'),
  category: document.getElementById('category'),
  due: document.getElementById('due'),
  priority: document.getElementById('priority'),
};

let all = [];

function parseDate(s){
  if(!s) return null;
  const [y,m,d] = s.split('-').map(Number);
  return new Date(y,m-1,d);
}

async function fetchTasks() {
  const res = await fetch(API);
  all = await res.json();
  all.forEach((t,i)=>{ if(t._idx===undefined) t._idx=i; });
  render();
}

async function addTask() {
  const payload = {
    title: els.title.value.trim(),
    notes: els.notes.value.trim(),
    category: els.category.value.trim(),
    due: els.due.value,
    priority: els.priority.value
  };
  if (!payload.title) return;
  await fetch(API, {
    method: 'POST',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify(payload)
  });
  ['title','notes','category','due'].forEach(k => els[k].value='');
  els.priority.value = 'Medium';
  await fetchTasks();
}

async function toggle(id) {
  await fetch(`${API}/toggle?id=${id}`, { method: 'PATCH' });
  await fetchTasks();
}

async function removeTask(id) {
  await fetch(`${API}?id=${id}`, { method: 'DELETE' });
  await fetchTasks();
}

async function updateTask(id, payload) {
  await fetch(`${API}?id=${id}`, {
    method: 'PUT',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify(payload)
  });
  await fetchTasks();
}

function priorityRank(p){
  return {High:3, Medium:2, Low:1}[p] || 0;
}

function isOverdue(t){
  if(t.done) return false;
  const d = parseDate(t.due);
  if(!d) return false;
  const today = new Date(); today.setHours(0,0,0,0);
  return d < today;
}

function itemTemplate(t) {
  const li = document.createElement('li');
  li.className = 'item' + (t.done ? ' done' : '') + (isOverdue(t) ? ' overdue' : '');

  const checkbox = document.createElement('input');
  checkbox.type = 'checkbox';
  checkbox.checked = t.done;
  checkbox.addEventListener('change', () => toggle(t.id));

  const wrap = document.createElement('div');
  wrap.style.flex = '1';

  const title = document.createElement('div');
  title.className = 'title';
  title.textContent = t.title;

  const notes = document.createElement('div');
  notes.className = 'notes';
  notes.textContent = t.notes || '';

  const meta = document.createElement('div');
  meta.style.display='flex'; meta.style.gap='8px'; meta.style.flexWrap='wrap';
  if(t.category){ const c=document.createElement('span'); c.className='kpill'; c.textContent=t.category; meta.appendChild(c); }
  if(t.due){ const d=document.createElement('span'); d.className='kpill'; d.textContent=`Due ${t.due}`; meta.appendChild(d); }
  if(t.priority){ const p=document.createElement('span'); p.className='kpill ' + (t.priority==='High'?'high': (t.priority==='Low'?'low':'')); p.textContent=t.priority; meta.appendChild(p); }

  wrap.appendChild(title);
  if (t.notes) wrap.appendChild(notes);
  if (meta.childNodes.length) wrap.appendChild(meta);

  const actions = document.createElement('div');
  actions.className = 'actions';

  const editBtn = document.createElement('button');
  editBtn.textContent = 'Edit';
  editBtn.onclick = () => {
    const nt = prompt('Ubah judul:', t.title) ?? t.title;
    const nn = prompt('Ubah catatan:', t.notes ?? '') ?? t.notes;
    const nc = prompt('Ubah kategori:', t.category ?? '') ?? t.category;
    const nd = prompt('Ubah due (YYYY-MM-DD):', t.due ?? '') ?? t.due;
    const np = prompt('Ubah prioritas (Low/Medium/High):', t.priority ?? 'Medium') ?? t.priority;
    updateTask(t.id, { title: nt, notes: nn, category: nc, due: nd, priority: np, done: t.done });
  };

  const delBtn = document.createElement('button');
  delBtn.textContent = 'Hapus';
  delBtn.onclick = () => removeTask(t.id);

  actions.appendChild(editBtn);
  actions.appendChild(delBtn);

  li.appendChild(checkbox);
  li.appendChild(wrap);
  li.appendChild(actions);
  return li;
}

function render() {
  let filtered = [...all];
  const f = els.filter.value;
  if (f === 'todo') filtered = all.filter(t => !t.done);
  if (f === 'done') filtered = all.filter(t => t.done);
  if (f === 'overdue') filtered = all.filter(t => isOverdue(t));

  const s = els.sort.value;
  filtered.sort((a,b)=>{
    if(s==='priority-desc') return priorityRank(b.priority)-priorityRank(a.priority);
    if(s==='due-asc') {
      const da = parseDate(a.due)?.getTime() ?? Infinity;
      const db = parseDate(b.due)?.getTime() ?? Infinity;
      return da - db;
    }
    if(s==='created-asc') return (a._idx??0)-(b._idx??0);
    if(s==='created-desc') return (b._idx??0)-(a._idx??0);
    return 0;
  });

  els.list.innerHTML = '';
  filtered.forEach(t => els.list.appendChild(itemTemplate(t)));

  const done = all.filter(t => t.done).length;
  els.total.textContent = all.length;
  els.done.textContent = done;
  els.todo.textContent = all.length - done;
}

els.add.addEventListener('click', addTask);
els.filter.addEventListener('change', render);
els.sort.addEventListener('change', render);

document.addEventListener('keydown', e => {
  if (e.key === 'Enter' && document.activeElement === els.title) {
    addTask();
  }
});

fetchTasks();
