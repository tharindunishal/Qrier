// KeepAwake keeps the phone's screen on while files upload.
//
// The Screen Wake Lock API would be the clean way, but browsers only allow
// it over HTTPS and Qrier is plain HTTP. Instead, this plays a tiny,
// invisible video, because phones keep the screen on during video playback.
// It's the approach NoSleep.js uses; keepawake.mp4 is NoSleep.js's video
// (MIT license, see README credits). This code is Qrier's own.
//
// Details that matter, learned from how browsers decide what counts as
// "watching a video":
//   - The video has a silent audio track and is NOT muted. Android Chrome
//     only keeps the screen on for an off-screen video that plays audio,
//     and iOS treats muted video like a GIF. The track is silent, so
//     nothing is heard.
//   - It loops by jumping back, not with the "loop" attribute: iOS lets
//     the screen sleep for looping videos (they're usually backgrounds).
//   - play() must first be called during a tap (iOS rule), so start() is
//     called from the Send and Retry button handlers.
'use strict';

window.KeepAwake = (function () {
  let video = null;
  let active = false;

  function create() {
    const v = document.createElement('video');
    v.setAttribute('playsinline', '');            // iOS: play in the page, not full screen
    v.setAttribute('x-webkit-airplay', 'deny');   // no AirPlay button for this video
    v.setAttribute('aria-hidden', 'true');
    v.disableRemotePlayback = true;               // no Chromecast button either
    v.preload = 'auto';
    v.src = 'keepawake.mp4';
    // Off-screen but in the document: iOS needs it attached to the page.
    v.style.cssText = 'position:absolute;left:-100%;top:-100%;width:1px;height:1px;pointer-events:none;';

    // The video is about 1 s long; jump back before it ends.
    v.addEventListener('timeupdate', () => {
      if (v.currentTime > 0.5) v.currentTime = Math.random() * 0.5;
    });
    // If it ends or the system pauses it anyway, start it again.
    v.addEventListener('ended', resume);
    v.addEventListener('pause', () => setTimeout(resume, 250));

    document.body.appendChild(v);
    return v;
  }

  function resume() {
    if (!active || document.hidden) return;
    playQuietly();
  }

  function playQuietly() {
    // play() returns a Promise in modern browsers. If the browser refuses,
    // there's nothing more to do: the on-screen banner still asks the
    // user to keep the screen open.
    try {
      const p = video.play();
      if (p && p.catch) p.catch(() => {});
    } catch (e) { /* ignore */ }
  }

  // When the user comes back to the page, the browser will have paused the
  // video: restart it.
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) resume();
  });

  return {
    // start must be called from a tap handler (Send, Retry).
    start() {
      if (!video) video = create();
      active = true;
      playQuietly();
    },
    stop() {
      active = false;
      if (video) video.pause();
    },
    // For tests: is the video meant to be running, and is it?
    state() {
      return { active, playing: !!video && !video.paused, time: video ? video.currentTime : 0 };
    },
  };
})();
