const terminal = document.querySelector('[data-terminal]');

if (terminal) {
  const form = terminal.querySelector('form');
  const field = form.querySelector('input');
  const output = terminal.querySelector('[data-terminal-output]');
  const links = Array.from(terminal.querySelectorAll('[data-command]'));
  const commands = new Map(links.map((link) => [link.dataset.command, link]));
  const history = [];
  let historyIndex = 0;

  function appendOutput(command, response) {
    const line = document.createElement('div');
    line.textContent = `$ ${command}\n${response}`;
    output.append(line);
    output.scrollTop = output.scrollHeight;
  }

  form.hidden = false;
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    const input = field.value.trim();
    if (!input) return;

    const command = input.toLowerCase();
    history.push(input);
    historyIndex = history.length;
    field.value = '';

    if (command === 'clear') {
      output.replaceChildren();
    } else if (command === 'help') {
      appendOutput(input, `Commands: ${['help', ...commands.keys(), 'clear'].join(', ')}`);
    } else if (commands.has(command)) {
      commands.get(command).click();
    } else {
      appendOutput(input, 'Unknown command. Type help to see the available commands.');
    }
  });

  field.addEventListener('keydown', (event) => {
    if (history.length === 0 || !['ArrowUp', 'ArrowDown'].includes(event.key)) return;
    event.preventDefault();
    const direction = event.key === 'ArrowUp' ? -1 : 1;
    historyIndex = Math.max(0, Math.min(history.length, historyIndex + direction));
    field.value = history[historyIndex] ?? '';
  });
}
