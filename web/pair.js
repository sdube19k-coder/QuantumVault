const el = id => document.getElementById(id);
let token, timer, generation = 0;
async function call(Action, extra = {}) {
  const res = await fetch('/companion', {
    method: 'POST', redirect: 'error', headers: {'Content-Type':'application/json'},
    body: JSON.stringify({Action,Token:token,...extra})
  });
  if (!res.ok) throw Error();
  return res.json();
}
function finish(message) {
  generation++;
  clearTimeout(timer);
  token = undefined;
  for (const id of ['invite','compare','request','cancel']) el(id).hidden = true;
  el('qr').removeAttribute('src');
  el('state').textContent = message;
  el('start').hidden = false;
}
async function poll(epoch) {
  try {
    const {State, Match, Request, Account, ID, Chain} = await call('status');
    if (epoch !== generation) return;
    if (Account) {
      el('ledger').hidden = false;
      el('balance').textContent = Account.Balance + ' test QVT • Block ' + Account.Height + ' • ' + Account.Chain;
      el('entries').replaceChildren(...Account.History.map(tx => {
        const item = document.createElement('p');
        item.className = 'receipt';
        item.textContent = 'Block ' + tx.Height + ' • ' + tx.Amount + ' QVT to ' + tx.Recipient +
          ' • Fee ' + tx.Fee + ' • Nonce ' + tx.Nonce + ' • Transaction ' + tx.ID;
        return item;
      }));
    }
    if (State === 'finalized') return finish('Finalized • ' + ID);
    if (['pending','unknown'].includes(State)) {
      el('cancel').hidden = true;
      el('state').textContent = 'Submitted for verification. Finality unconfirmed. Check history before retrying.';
      timer = setTimeout(() => poll(epoch), 1500);
      return;
    }
    if (State === 'verified') return finish('Device proof and ML-DSA-65 signature verified. No transfer submitted.');
    if (State === 'rejected') return finish('Rejected on the phone.');
    el('invite').hidden = State !== 'waiting';
    el('compare').hidden = !['confirmed','compare'].includes(State);
    el('match').textContent = Match;
    el('request').hidden = State !== 'confirmed';
    el('state').textContent = State === 'review'
      ? 'Waiting for phone approval • ' + Request.Amount + ' units to ' + Request.Recipient
      : State === 'confirmed' ? (Chain?'Test QVT • '+Chain:'Preview only')+' • Check the code before sending.' : 'Waiting for phone confirmation.';
    timer = setTimeout(() => poll(epoch), 1200);
  } catch { if (epoch === generation) finish('Session unavailable, expired or revoked.'); }
}
el('start').onclick = async () => {
  el('ledger').hidden = true;el('request').reset();el('state').textContent='';el('start').hidden = true;
  try {
    const data = await call('start');
    token = data.Token;
    el('recipient').pattern=data.Chain?'community-pool|[a-f0-9]{64}':'[a-z0-9][a-z0-9\\-]{0,39}';
    el('code').textContent = data.Code;
    el('qr').src = 'data:image/png;base64,' + data.Image;
    el('cancel').hidden = false;
    poll(++generation);
  } catch { finish('Could not start a session.'); }
};
el('request').onsubmit = async event => {
  event.preventDefault();
  el('request').hidden = true;
  clearTimeout(timer);
  const epoch = ++generation;
  try {
    await call('request',{Recipient:el('recipient').value,Amount:el('amount').valueAsNumber});
    if (epoch === generation) poll(epoch);
  } catch { if (epoch === generation) poll(epoch); }
};
el('cancel').onclick = async () => {
  try { await call('revoke'); finish('Session revoked.'); }
  catch { finish('Could not confirm revocation. Session expires automatically.'); }
};

