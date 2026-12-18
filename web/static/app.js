// Qrier upload page: single-file upload (build step 3).
//
// Plain JavaScript, no frameworks, no build step. The page is served over
// plain HTTP, so it must not rely on secure-context-only browser APIs.
'use strict';

(function () {
  var $ = function (id) { return document.getElementById(id); };

  var input = $('file');
  var pickText = $('pick-text');
  var pickLabel = $('pick-label');
  var sendBtn = $('send');
  var alertBox = $('alert');
  var item = $('item');
  var itemName = $('item-name');
  var itemSize = $('item-size');
  var itemFill = $('item-fill');
  var itemStatus = $('item-status');

  var file = null;      // the chosen File
  var uploading = false;

  input.addEventListener('change', function () {
    if (uploading) return;
    file = input.files && input.files[0] ? input.files[0] : null;
    hideAlert();
    if (!file) {
      item.hidden = true;
      sendBtn.disabled = true;
      return;
    }
    itemName.textContent = file.name;
    itemSize.textContent = formatBytes(file.size);
    setProgress(0, '');
    setStatus('Ready to send', '');
    item.hidden = false;
    sendBtn.disabled = false;
    pickText.textContent = 'Choose a different file';
  });

  sendBtn.addEventListener('click', function () {
    if (file && !uploading) upload(file);
  });

  function upload(f) {
    uploading = true;
    hideAlert();
    sendBtn.disabled = true;
    pickLabel.classList.add('disabled');
    input.disabled = true;
    setStatus('Uploading…', '');

    // Speed is measured over the last couple of seconds of progress events.
    var samples = [{ t: Date.now(), loaded: 0 }];

    // XMLHttpRequest, not fetch: only XHR reports upload progress.
    var xhr = new XMLHttpRequest();
    // Relative URL: resolves to /<token>/upload. The name is URL-encoded,
    // so any characters (Sinhala, spaces, emoji) arrive intact.
    xhr.open('POST', 'upload?name=' + encodeURIComponent(f.name) + '&size=' + f.size);
    xhr.setRequestHeader('Content-Type', 'application/octet-stream');

    xhr.upload.onprogress = function (e) {
      var now = Date.now();
      samples.push({ t: now, loaded: e.loaded });
      while (samples.length > 2 && now - samples[0].t > 3000) samples.shift();
      var first = samples[0];
      var secs = (now - first.t) / 1000;
      var speed = secs > 0.3 ? (e.loaded - first.loaded) / secs : 0;

      var fraction = f.size > 0 ? e.loaded / f.size : 1;
      setProgress(fraction, '');
      setStatus(Math.floor(fraction * 100) + '%' +
        (speed > 0 ? ' · ' + formatBytes(speed) + '/s' : ''), '');
    };

    xhr.onload = function () {
      if (xhr.status === 200) {
        var savedAs = f.name;
        try { savedAs = JSON.parse(xhr.responseText).savedAs; } catch (e) { /* keep f.name */ }
        setProgress(1, 'ok');
        setStatus('Done · saved as ' + savedAs, 'ok');
        finish(true);
      } else if (xhr.status === 403) {
        fail('This link is no longer valid. Qrier was probably restarted: scan the new QR code on your computer.');
      } else {
        fail('Upload failed: ' + (xhr.responseText || ('error ' + xhr.status)).trim());
      }
    };
    // onerror fires when the request couldn't complete at all: Qrier was
    // stopped, the Wi-Fi dropped, or the computer is unreachable.
    xhr.onerror = function () {
      fail("Can't reach your computer. Check that Qrier is still running and that your phone is on the same Wi-Fi.");
    };

    xhr.send(f); // sends the File itself as the body; the browser streams it
  }

  function fail(message) {
    setProgress(null, 'err');
    setStatus('Failed', 'err');
    showAlert(message);
    finish(false);
  }

  function finish(ok) {
    uploading = false;
    input.disabled = false;
    pickLabel.classList.remove('disabled');
    input.value = ''; // so picking the same file again still fires "change"
    if (ok) {
      file = null;
      sendBtn.disabled = true;
      pickText.textContent = 'Choose another file';
    } else {
      sendBtn.disabled = false;
      sendBtn.textContent = 'Try again';
    }
  }

  // fraction: 0..1, or null to keep the current width.
  function setProgress(fraction, state) {
    if (fraction !== null) itemFill.style.width = (fraction * 100).toFixed(1) + '%';
    itemFill.className = 'fill' + (state ? ' ' + state : '');
  }

  function setStatus(text, state) {
    itemStatus.textContent = text;
    itemStatus.className = 'item-status' + (state ? ' ' + state : ' muted');
  }

  function showAlert(message) {
    alertBox.textContent = message;
    alertBox.hidden = false;
  }

  function hideAlert() {
    alertBox.hidden = true;
    sendBtn.textContent = 'Send';
  }

  // Decimal units, like iOS, Android and Ubuntu (1 MB = 1,000,000 bytes).
  function formatBytes(n) {
    if (n < 1000) return Math.round(n) + ' B';
    var units = ['KB', 'MB', 'GB', 'TB'];
    for (var i = 0; i < units.length; i++) {
      n /= 1000;
      if (n < 999.95 || i === units.length - 1) return n.toFixed(1) + ' ' + units[i];
    }
  }
})();
