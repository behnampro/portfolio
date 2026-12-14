const editor = document.querySelector('[data-markdown-editor]');
if (editor) {
  const button = editor.querySelector('[data-preview]');
  const result = editor.querySelector('[data-preview-output]');
  const body = editor.querySelector('#body');
  const language = editor.querySelector('#language');
  button.hidden = false;
  button.addEventListener('click', async () => {
    if (!result.hidden) {
      result.hidden = true;
      body.hidden = false;
      button.textContent = 'Preview Markdown';
      return;
    }
    button.disabled = true;
    try {
      const token = editor.querySelector('input[name="_token"]').value;
      const response = await fetch(editor.dataset.previewUrl, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-TOKEN': token, Accept: 'text/html' },
        body: JSON.stringify({ body: body.value }),
      });
      if (!response.ok || response.redirected) throw new Error('Preview unavailable');
      result.innerHTML = await response.text();
      result.removeAttribute('tabindex');
      result.dir = language.value === 'fa' ? 'rtl' : 'ltr';
      result.lang = language.value;
      body.hidden = true;
      button.textContent = 'Edit Markdown';
    } catch {
      result.textContent = 'The preview could not be loaded. Save the article and use the saved preview.';
      button.textContent = 'Dismiss preview';
    } finally {
      result.hidden = false;
      button.disabled = false;
    }
  });
}
