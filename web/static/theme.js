// Theme: Auto (follow the phone), Light or Dark.
//
// This file is loaded in <head>, before the stylesheet and before anything
// is drawn, so the saved theme is applied before the first paint: no flash
// of the wrong theme. (It's a file, not an inline <script>, because the
// page's Content-Security-Policy forbids inline scripts.)
//
// How it works: Light and Dark set data-theme="light|dark" on <html>, and
// the CSS picks colours from it. Auto removes the attribute, and the CSS
// follows prefers-color-scheme, which browsers update live when the phone
// switches between light and dark mode.
'use strict';

(function () {
  const KEY = 'qrier-theme';
  const CHOICES = ['auto', 'light', 'dark'];
  const root = document.documentElement;
  const darkQuery = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;

  // localStorage can throw (Safari private browsing, storage disabled), so
  // every access is wrapped. Without storage the choice lasts for this page only.
  function load() {
    try {
      const v = localStorage.getItem(KEY);
      return CHOICES.indexOf(v) >= 0 ? v : 'auto';
    } catch (e) {
      return 'auto';
    }
  }

  function save(choice) {
    try {
      if (choice === 'auto') localStorage.removeItem(KEY);
      else localStorage.setItem(KEY, choice);
    } catch (e) { /* not saved; that's fine */ }
  }

  function apply(choice) {
    if (choice === 'auto') root.removeAttribute('data-theme');
    else root.setAttribute('data-theme', choice);
    updateThemeColor();
  }

  // Colours the browser's own bars (Safari's toolbar, Android's status
  // bar) to match the page. It must follow Auto changes too.
  function updateThemeColor() {
    const meta = document.querySelector('meta[name="theme-color"]');
    if (!meta) return;
    const t = root.getAttribute('data-theme');
    const dark = t ? t === 'dark' : !!(darkQuery && darkQuery.matches);
    meta.setAttribute('content', dark ? '#0f1115' : '#f6f7f9');
  }

  let current = load();
  apply(current);

  if (darkQuery) {
    // addEventListener on MediaQueryList is newer; addListener is the old name.
    if (darkQuery.addEventListener) darkQuery.addEventListener('change', updateThemeColor);
    else if (darkQuery.addListener) darkQuery.addListener(updateThemeColor);
  }

  // Wire up the Auto / Light / Dark switch once the page is parsed.
  document.addEventListener('DOMContentLoaded', () => {
    updateThemeColor();
    const inputs = document.querySelectorAll('input[name="theme"]');
    for (const input of inputs) {
      input.checked = input.value === current;
      input.addEventListener('change', () => {
        if (!input.checked) return;
        current = input.value;
        save(current);
        apply(current);
      });
    }
  });
})();
