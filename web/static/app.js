// Qrier upload page.
//
// Plain JavaScript, no frameworks, no build step. The page is served over
// plain HTTP (a "non-secure context"), so it must not rely on browser APIs
// that need HTTPS, such as crypto.randomUUID or the Wake Lock API.
'use strict';

(function () {
  const $ = (id) => document.getElementById(id);

  const el = {
    input: $('file'),
    pick: $('pick'),
    pickText: $('pick-text'),
    list: $('list'),
    hint: $('hint'),
    actions: $('actions'),
    send: $('send'),
    alert: $('alert'),
    keepOpen: $('keep-open'),
    overall: $('overall'),
    overallText: $('overall-text'),
    overallSpeed: $('overall-speed'),
    overallFill: $('overall-fill'),
    done: $('done'),
    doneIcon: $('done-icon'),
    doneTitle: $('done-title'),
    doneDetail: $('done-detail'),
    retryAll: $('retry-all'),
    sendMore: $('send-more'),
  };

  // The page is in one of three states:
  //   'pick'     choosing files; files can be added and removed
  //   'sending'  uploading, one file at a time
  //   'finished' completion screen; failed files can be retried
  let state = 'pick';

  // Every chosen file: { file, status, loaded, error, savedAs, dom }.
  // status is 'waiting' | 'uploading' | 'done' | 'failed'.
  let items = [];

  // The upload run in progress (one tap of Send or Retry), or null.
  let run = null;

  const MESSAGES = {
    unreachable: "Can't reach your computer. Check that Qrier is still running and that your phone is on the same Wi-Fi.",
    expired: 'This link is no longer valid. Qrier was probably restarted: scan the new QR code on your computer.',
  };

  // ---- Picking files ----

  el.input.addEventListener('change', () => {
    // Copy the FileList into an array first: clearing the input below
    // empties the FileList, but the File objects stay valid.
    const files = Array.from(el.input.files || []);
    el.input.value = ''; // so choosing the same file again still fires "change"
    if (state !== 'pick') return;
    for (const file of files) {
      items.push({ file, status: 'waiting', loaded: 0, error: '', savedAs: '', dom: null });
    }
    hideAlert();
    render();
  });

  el.send.addEventListener('click', () => {
    if (state === 'pick' && items.length) startRun(items.slice());
  });

  el.retryAll.addEventListener('click', () => {
    const failed = items.filter((it) => it.status === 'failed');
    if (state === 'finished' && failed.length) startRun(failed);
  });

  el.sendMore.addEventListener('click', () => {
    items = [];
    el.list.textContent = '';
    state = 'pick';
    hideAlert();
    render();
  });

  // Warn before leaving or reloading while files are uploading. iOS Safari
  // ignores this; the "keep this screen open" banner covers that case.
  window.addEventListener('beforeunload', (e) => {
    if (state !== 'sending') return;
    e.preventDefault();
    e.returnValue = ''; // older browsers need this to show the prompt
    return '';
  });

  // ---- Uploading ----

  // Always called straight from a button tap: iOS only lets the
  // keep-awake video start during a user gesture.
  function startRun(runItems) {
    KeepAwake.start();
    hideAlert();
    for (const it of runItems) {
      it.status = 'waiting';
      it.loaded = 0;
      it.error = '';
    }
    run = {
      items: runItems,
      index: 0,            // position of the file being sent
      batch: randomId(),   // lets the terminal print a summary per run
      totalBytes: runItems.reduce((sum, it) => sum + it.file.size, 0),
      finishedBytes: 0,    // bytes of files already finished (sent or failed)
      samples: [],         // recent {t, bytes} points for the speed figure
    };
    state = 'sending';
    render();
    next();
  }

  function next() {
    if (run.index >= run.items.length) {
      finishRun();
      return;
    }
    uploadItem(run.items[run.index], run.index + 1, run.items.length);
  }

  function uploadItem(it, position, total) {
    it.status = 'uploading';
    it.loaded = 0;
    renderItem(it);
    renderOverall();

    const f = it.file;
    const query = 'name=' + encodeURIComponent(f.name) +
      '&size=' + f.size +
      '&batch=' + run.batch + '&index=' + position + '&total=' + total;

    // XMLHttpRequest, not fetch: only XHR reports upload progress.
    const xhr = new XMLHttpRequest();
    // Relative URL: resolves to /<token>/upload, so the token comes along.
    xhr.open('POST', 'upload?' + query);
    xhr.setRequestHeader('Content-Type', 'application/octet-stream');

    xhr.upload.onprogress = (e) => {
      it.loaded = Math.min(e.loaded, f.size);
      addSpeedSample();
      renderItem(it);
      renderOverall();
    };

    xhr.onload = () => {
      if (xhr.status === 200) {
        let savedAs = f.name;
        try { savedAs = JSON.parse(xhr.responseText).savedAs || savedAs; } catch (err) { /* keep f.name */ }
        it.savedAs = savedAs;
        itemFinished(it, 'done');
      } else if (xhr.status === 403) {
        // The token is wrong, so every other file would fail the same way.
        showAlert(MESSAGES.expired);
        itemFinished(it, 'failed', 'Link expired');
        for (let i = run.index + 1; i < run.items.length; i++) {
          run.items[i].status = 'failed';
          run.items[i].error = 'Link expired';
          renderItem(run.items[i]);
        }
        run.index = run.items.length; // skip the rest
      } else {
        const text = (xhr.responseText || '').trim();
        itemFinished(it, 'failed', text.replace(/^Upload failed: /, '') || 'Error ' + xhr.status);
      }
      run.index++;
      next();
    };

    // onerror fires when the request couldn't complete at all: Qrier was
    // stopped, the Wi-Fi dropped, or the computer is unreachable. Carry on
    // with the next file: a short Wi-Fi hiccup shouldn't fail the rest.
    xhr.onerror = () => {
      showAlert(MESSAGES.unreachable);
      itemFinished(it, 'failed', "Couldn't reach your computer");
      run.index++;
      next();
    };

    xhr.send(f); // the File itself is the body; the browser streams it from storage
  }

  function itemFinished(it, status, error) {
    it.status = status;
    it.error = error || '';
    if (status === 'done') it.loaded = it.file.size;
    run.finishedBytes += it.file.size; // failed files count as "processed"
    renderItem(it);
    renderOverall();
  }

  function finishRun() {
    // Tell Qrier the batch is over so the terminal can print a summary.
    // Fire and forget: nothing depends on the answer.
    const end = new XMLHttpRequest();
    end.open('POST', 'batch-done?batch=' + run.batch + '&total=' + run.items.length);
    end.send();

    run = null;
    KeepAwake.stop();
    state = 'finished';
    render();
  }

  // Speed over the last ~3 seconds, across files.
  function addSpeedSample() {
    const now = Date.now();
    const bytes = run.finishedBytes + currentLoaded();
    run.samples.push({ t: now, bytes });
    while (run.samples.length > 2 && now - run.samples[0].t > 3000) run.samples.shift();
  }

  function currentSpeed() {
    const s = run.samples;
    if (s.length < 2) return 0;
    const secs = (s[s.length - 1].t - s[0].t) / 1000;
    return secs >= 0.3 ? (s[s.length - 1].bytes - s[0].bytes) / secs : 0;
  }

  function currentLoaded() {
    const it = run.items[run.index];
    return it && it.status === 'uploading' ? it.loaded : 0;
  }

  // ---- Rendering ----

  function render() {
    const picking = state === 'pick';
    el.pick.hidden = !picking;
    el.pickText.textContent = items.length ? 'Add more files' : 'Choose files';
    el.actions.hidden = !picking || items.length === 0;
    el.hint.hidden = !picking || items.length > 0;
    el.overall.hidden = state !== 'sending';
    el.keepOpen.hidden = state !== 'sending';
    el.done.hidden = state !== 'finished';

    if (picking && items.length) {
      const bytes = items.reduce((sum, it) => sum + it.file.size, 0);
      el.send.textContent = 'Send ' + plural(items.length, 'file') + ' · ' + formatBytes(bytes);
    }
    if (state === 'finished') renderDone();
    if (state === 'sending') renderOverall();

    for (const it of items) renderItem(it);
  }

  function renderOverall() {
    if (!run) return;
    const total = run.items.length;
    const position = Math.min(run.index + 1, total);
    const fraction = run.totalBytes > 0
      ? (run.finishedBytes + currentLoaded()) / run.totalBytes
      : position / total;
    el.overallText.textContent = 'File ' + position + ' of ' + total + ' · ' + percent(fraction);
    const speed = currentSpeed();
    el.overallSpeed.textContent = speed > 0 ? formatBytes(speed) + '/s' : '';
    setFill(el.overallFill, fraction, '');
  }

  function renderDone() {
    const sent = items.filter((it) => it.status === 'done').length;
    const failed = items.filter((it) => it.status === 'failed').length;
    if (failed === 0) {
      el.doneIcon.textContent = '✓';
      el.doneIcon.className = 'done-icon ok';
      el.doneTitle.textContent = 'All done — ' + plural(sent, 'file') + ' sent';
      el.doneDetail.textContent = 'Your files are in the Qrier folder on your computer.';
    } else {
      el.doneIcon.textContent = '!';
      el.doneIcon.className = 'done-icon err';
      el.doneTitle.textContent = sent > 0
        ? plural(sent, 'file') + ' sent, ' + failed + ' failed'
        : 'Nothing was sent — ' + plural(failed, 'file') + ' failed';
      el.doneDetail.textContent = 'Tap Retry to send the failed files again.';
    }
    el.retryAll.hidden = failed === 0;
    el.retryAll.textContent = failed === 1 ? 'Retry failed file' : 'Retry all ' + failed + ' failed';
  }

  // Builds the list row for an item once, then updates it in place.
  function renderItem(it) {
    if (!it.dom) it.dom = buildItem(it);
    const d = it.dom;

    d.remove.hidden = state !== 'pick';
    d.retry.hidden = !(state === 'finished' && it.status === 'failed');
    d.li.className = 'item ' + it.status;

    // Before the first send, rows only show name and size.
    const showProgress = state !== 'pick';
    d.bar.hidden = !showProgress;
    d.statusRow.hidden = !showProgress;
    if (!showProgress) return;

    let text;
    let fill = it.file.size > 0 ? it.loaded / it.file.size : (it.status === 'done' ? 1 : 0);
    switch (it.status) {
      case 'waiting':
        text = 'Waiting';
        break;
      case 'uploading': {
        const speed = run ? currentSpeed() : 0;
        text = 'Uploading · ' + percent(fill) + (speed > 0 ? ' · ' + formatBytes(speed) + '/s' : '');
        break;
      }
      case 'done':
        text = it.savedAs && it.savedAs !== it.file.name ? 'Sent · saved as ' + it.savedAs : 'Sent';
        fill = 1;
        break;
      case 'failed':
        text = 'Failed' + (it.error ? ' — ' + it.error : '');
        break;
    }
    d.status.textContent = text;
    setFill(d.fill, fill, it.status === 'done' ? 'ok' : it.status === 'failed' ? 'err' : '');
  }

  // DOM is built with createElement and textContent (never innerHTML), so
  // a file name can't inject HTML into the page.
  function buildItem(it) {
    const li = document.createElement('li');

    const row = document.createElement('div');
    row.className = 'row';
    const name = document.createElement('span');
    name.className = 'item-name grow';
    name.textContent = it.file.name;
    const size = document.createElement('span');
    size.className = 'item-size muted small';
    size.textContent = formatBytes(it.file.size);
    const remove = document.createElement('button');
    remove.type = 'button';
    remove.className = 'icon-button';
    remove.textContent = '×';
    remove.setAttribute('aria-label', 'Remove ' + it.file.name);
    remove.addEventListener('click', () => {
      if (state !== 'pick') return;
      items = items.filter((x) => x !== it);
      li.remove();
      render();
    });
    row.append(name, size, remove);

    const bar = document.createElement('div');
    bar.className = 'bar';
    const fill = document.createElement('div');
    fill.className = 'fill';
    bar.append(fill);

    const statusRow = document.createElement('div');
    statusRow.className = 'row status-row';
    const status = document.createElement('span');
    status.className = 'item-status grow';
    const retry = document.createElement('button');
    retry.type = 'button';
    retry.className = 'button secondary small-button';
    retry.textContent = 'Retry';
    retry.addEventListener('click', () => {
      if (state === 'finished' && it.status === 'failed') startRun([it]);
    });
    statusRow.append(status, retry);

    li.append(row, bar, statusRow);
    el.list.append(li);
    return { li, remove, retry, bar, fill, status, statusRow };
  }

  function setFill(fillEl, fraction, cls) {
    fillEl.style.width = (Math.max(0, Math.min(1, fraction)) * 100).toFixed(1) + '%';
    fillEl.className = 'fill' + (cls ? ' ' + cls : '');
  }

  function showAlert(message) {
    el.alert.textContent = message;
    el.alert.hidden = false;
  }

  function hideAlert() {
    el.alert.hidden = true;
  }

  // ---- Helpers ----

  // A short random ID. crypto.getRandomValues works over plain HTTP
  // (unlike crypto.randomUUID); Math.random is a fallback for very old browsers.
  function randomId() {
    const bytes = new Uint8Array(8);
    if (window.crypto && crypto.getRandomValues) {
      crypto.getRandomValues(bytes);
    } else {
      for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256);
    }
    return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  }

  function percent(fraction) {
    return Math.floor(Math.max(0, Math.min(1, fraction)) * 100) + '%';
  }

  function plural(n, word) {
    return n + ' ' + word + (n === 1 ? '' : 's');
  }

  // Decimal units, like iOS, Android and Ubuntu (1 MB = 1,000,000 bytes).
  // Matches internal/units/units.go.
  function formatBytes(n) {
    if (n < 1000) return Math.round(n) + ' B';
    const units = ['KB', 'MB', 'GB', 'TB'];
    for (let i = 0; i < units.length; i++) {
      n /= 1000;
      if (n < 999.95 || i === units.length - 1) return n.toFixed(1) + ' ' + units[i];
    }
  }

  render();
})();
