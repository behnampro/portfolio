const editor = document.querySelector('[data-portfolio-editor]');

if (editor) {
  const form = editor.closest('form');
  const source = form.querySelector('textarea[name="content"]');
  let draft;
  try {
    draft = JSON.parse(source.value);
  } catch {
    // Leave the source available so the owner can correct invalid JSON.
  }
  if (draft && typeof draft === 'object' && !Array.isArray(draft)) {
    document.querySelector('[data-admin-source]').hidden = true;
    startEditor(draft, editor, form, source);
  }
}

function startEditor(draft, root, form, source) {
  const text = (label, key, required = false) => ({label, key, required});
  const profileFields = [
    text('Name', 'name', true), text('Headline', 'headline', true), text('Location', 'location'),
    text('Language', 'language'), {label: 'About', key: 'about', multiline: true, required: true},
  ];
  const sections = [
    {key: 'experiences', label: 'Work experience', item: 'role', title: 'title', fields: [
      text('Job title', 'title', true), text('Company', 'company', true), text('Employment type', 'employment_type'),
      {label: 'Company URL', key: 'company_url', type: 'url'},
      {label: 'Start month', key: 'started_month', type: 'month', required: true},
      {label: 'End month (leave blank for current roles)', key: 'ended_month', type: 'month', nullable: true},
      {label: 'Highlights (one per line)', key: 'highlights', multiline: true, lines: true},
    ]},
    {key: 'education', label: 'Education', item: 'education entry', title: 'school', fields: [
      text('School', 'school', true), text('Degree', 'degree', true), text('Field', 'field'),
      {label: 'Start year', key: 'started_year', type: 'number', required: true},
      {label: 'End year', key: 'ended_year', type: 'number', required: true},
    ]},
    {key: 'projects', label: 'Projects', item: 'project', title: 'title', fields: [
      text('Project title', 'title', true), {label: 'Project URL', key: 'url', type: 'url'},
      {label: 'Description', key: 'description', multiline: true},
    ]},
    {key: 'links', label: 'Contact links', item: 'link', title: 'label', fields: [
      text('Link label', 'label', true), {label: 'URL or email link', key: 'url', required: true},
    ]},
  ];

  function element(tag, label, className) {
    const node = document.createElement(tag);
    if (label) node.textContent = label;
    if (className) node.className = className;
    return node;
  }

  function field(model, descriptor, changed) {
    const wrapper = element('label', descriptor.label, 'field');
    const input = element(descriptor.multiline ? 'textarea' : 'input');
    let value = model[descriptor.key];
    if (descriptor.lines && Array.isArray(value)) value = value.join('\n');
    input.value = value ?? '';
    input.required = Boolean(descriptor.required);
    if (descriptor.multiline) {
      input.rows = 4;
    } else {
      input.type = descriptor.type ?? 'text';
    }
    input.addEventListener('input', () => {
      const typed = input.value;
      if (descriptor.lines) {
        model[descriptor.key] = typed.split('\n').map((line) => line.trim()).filter(Boolean);
      } else if (descriptor.type === 'number') {
        model[descriptor.key] = input.valueAsNumber || 0;
      } else {
        model[descriptor.key] = descriptor.nullable && typed === '' ? null : typed;
      }
      if (changed) changed();
    });
    wrapper.append(input);
    return wrapper;
  }

  function button(label, action, className = '') {
    const node = element('button', label, `button ${className}`.trim());
    node.type = 'button';
    node.addEventListener('click', action);
    return node;
  }

  draft.profile ??= {};
  root.append(element('h3', 'Profile', 'editor-heading'));
  const profile = element('div', '', 'field-grid');
  profile.append(...profileFields.map((descriptor) => field(draft.profile, descriptor)));
  root.append(profile);
  root.append(field(draft, {label: 'Résumé PDF URL', key: 'resume_url', type: 'url'}));
  root.append(field(draft, {label: 'Featured skills (one per line)', key: 'featured_skills', multiline: true, lines: true}));

  let added = 0;
  const editingStarted = Date.now().toString(36);
  for (const section of sections) {
    const container = element('section', '', 'editor-section');
    container.append(element('h3', section.label, 'editor-heading'));
    const records = element('div');
    const items = draft[section.key] ??= [];

    function updateRecords() {
      const details = Array.from(records.children);
      for (const [index, detail] of details.entries()) {
        const controls = detail.querySelectorAll('button');
        controls[0].disabled = index === 0;
        controls[1].disabled = index === details.length - 1;
      }
    }

    function makeRecord(record) {
      const detail = element('details', '', 'editor-record');
      const summary = element('summary', record[section.title] || `New ${section.item}`);
      const fields = element('div', '', 'field-grid');
      fields.append(...section.fields.map((descriptor) => field(record, descriptor, () => {
        summary.textContent = record[section.title] || `New ${section.item}`;
      })));

      function move(offset) {
        const position = items.indexOf(record);
        const destination = position + offset;
        if (destination < 0 || destination >= items.length) return;
        items.splice(position, 1);
        items.splice(destination, 0, record);
        if (offset < 0) detail.before(detail.previousElementSibling);
        else detail.after(detail.nextElementSibling);
        updateRecords();
      }

      const controls = element('div', '', 'admin-actions');
      controls.append(
        button('Move up', () => move(-1)),
        button('Move down', () => move(1)),
        button(`Remove ${section.item}`, () => {
          items.splice(items.indexOf(record), 1);
          detail.remove();
          updateRecords();
          add.focus();
        }, 'danger'),
      );
      detail.append(summary, fields, controls);
      return detail;
    }

    const add = button(`Add ${section.item}`, () => {
      const record = {id: `${section.item.replaceAll(' ', '-')}-${editingStarted}-${++added}`};
      items.push(record);
      const detail = makeRecord(record);
      records.append(detail);
      updateRecords();
      detail.open = true;
      detail.querySelector('input, textarea').focus();
    });
    records.append(...items.map(makeRecord));
    updateRecords();
    container.append(records, add);
    root.append(container);
  }

  form.addEventListener('invalid', (event) => {
    if (event.target.closest('details')) event.target.closest('details').open = true;
  }, true);

  source.required = false;
  form.addEventListener('submit', () => { source.value = JSON.stringify(draft); });
}
