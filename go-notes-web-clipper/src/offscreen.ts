chrome.runtime.onMessage.addListener((message, sender, reply) => {
  if (sender.id !== chrome.runtime.id || message?.type !== 'go-notes-copy-selection' || typeof message.text !== 'string') return;
  const field = document.querySelector('textarea')!;
  field.value = message.text;
  field.select();
  try {
    reply(document.execCommand('copy'));
  } finally {
    field.value = '';
  }
});
