// RTSPtoWebRTC player. Plays a stream from config.json (window.STREAM) or an
// arbitrary RTSP URL (window.RTSP_URL, via POST /stream). Sends a WebRTC
// offer, plays the answer and reconnects when the connection drops.
(() => {
  const $ = (id) => document.getElementById(id);
  const video = $('video');
  const stage = $('stage');
  const logBox = $('log');
  const name = window.STREAM;
  const rtspURL = window.RTSP_URL;
  let pc = null;
  let retry = null;
  let stats = null;

  const log = (msg) => {
    logBox.textContent += new Date().toLocaleTimeString() + '  ' + msg + '\n';
    logBox.scrollTop = logBox.scrollHeight;
  };

  const pill = (id, text) => {
    $(id).textContent = text;
    $(id).classList.toggle('hidden', !text);
  };

  // state: connecting | live | error
  const STATES = {
    connecting: { dot: 'bg-amber-400', text: 'CONNECTING', ice: 'bg-amber-50 text-amber-700', nav: 'bg-amber-400' },
    live: { dot: 'bg-red-500 animate-pulse', text: 'LIVE', ice: 'bg-green-50 text-green-700', nav: 'bg-green-500' },
    error: { dot: 'bg-slate-400', text: 'OFFLINE', ice: 'bg-red-50 text-red-700', nav: 'bg-red-500' },
  };
  const setState = (state) => {
    const s = STATES[state];
    stage.dataset.state = state;
    $('badge-dot').className = 'size-1.5 rounded-full ' + s.dot;
    $('badge-text').textContent = s.text;
    $('ice').className = 'rounded-md px-2 py-1 font-medium ' + s.ice;
    if (state === 'error') {
      $('ice').textContent = 'offline';
      pill('rate', '');
    }
    const nav = $('nav-dot');
    if (nav) nav.className = 'size-2 shrink-0 rounded-full ' + s.nav;
  };

  // Hide the password when showing a URL.
  if (rtspURL) {
    try {
      const u = new URL(rtspURL);
      if (u.password) u.password = '•••';
      $('title').textContent = u.toString();
    } catch { /* not parseable, keep as is */ }
  }

  const reconnect = (why) => {
    log(why + ', reconnecting in 3s');
    $('error-text').textContent = why;
    // 429 from max_viewers: the camera is fine, the stream is full.
    $('error-title').textContent = /maximum number of viewers/.test(why) ? 'Too many viewers' : "Can't reach the camera";
    setState('error');
    if (retry) return;
    retry = setTimeout(() => { retry = null; start(); }, 3000);
  };

  // Configured stream: ask which tracks it has, then exchange SDP.
  async function signalStream(conn) {
    const path = encodeURIComponent(name);
    const res = await fetch(window.BASE_PATH + 'stream/codec/' + path);
    if (!res.ok) throw new Error(await res.text());
    const tracks = await res.json();
    for (const t of tracks) conn.addTransceiver(t.Type, { direction: 'sendrecv' });
    pill('tracks', tracks.map((t) => t.Type).join(' + '));

    await conn.setLocalDescription(await conn.createOffer());
    const answer = await fetch(window.BASE_PATH + 'stream/receiver/' + path, {
      method: 'POST',
      body: new URLSearchParams({ suuid: name, data: btoa(conn.localDescription.sdp) }),
    });
    const body = await answer.text();
    if (!answer.ok) throw new Error(body);
    return atob(body);
  }

  // RTSP URL: tracks are unknown up front, so offer both and let the server pick.
  async function signalURL(conn) {
    conn.addTransceiver('video', { direction: 'sendrecv' });
    conn.addTransceiver('audio', { direction: 'sendrecv' });
    await conn.setLocalDescription(await conn.createOffer());
    const res = await fetch(window.BASE_PATH + 'stream', {
      method: 'POST',
      body: new URLSearchParams({ url: rtspURL, sdp64: btoa(conn.localDescription.sdp) }),
    });
    const body = await res.json().catch(() => ({ error: res.statusText }));
    if (!res.ok) throw new Error(body.error || res.statusText);
    pill('tracks', (body.tracks || []).join(' + '));
    return atob(body.sdp64);
  }

  // Incoming bitrate from WebRTC stats, once a second.
  function watchStats(conn) {
    clearInterval(stats);
    let last = null;
    stats = setInterval(async () => {
      if (conn !== pc) return clearInterval(stats);
      let bytes = 0;
      (await conn.getStats()).forEach((r) => { if (r.type === 'inbound-rtp') bytes += r.bytesReceived || 0; });
      const now = performance.now();
      const dt = now - (last ? last.t : now);
      if (last && dt > 0 && bytes >= last.bytes) {
        const mbps = ((bytes - last.bytes) * 8) / (dt * 1000);
        pill('rate', mbps >= 1 ? mbps.toFixed(1) + ' Mb/s' : Math.round(mbps * 1000) + ' kb/s');
      }
      last = { bytes, t: now };
    }, 1000);
  }

  async function start() {
    clearTimeout(retry);
    retry = null;
    if (pc) pc.close();
    setState('connecting');
    const conn = new RTCPeerConnection({ iceServers: window.ICE_SERVERS || [] });
    pc = conn;
    const media = new MediaStream();
    video.srcObject = media;
    conn.ontrack = (e) => { media.addTrack(e.track); log(e.track.kind + ' track'); };
    conn.oniceconnectionstatechange = () => {
      if (conn !== pc) return;
      const st = conn.iceConnectionState;
      $('ice').textContent = st;
      log('ice ' + st);
      if (st === 'failed' || st === 'disconnected') reconnect('Connection ' + st);
    };
    try {
      const sdp = rtspURL ? await signalURL(conn) : await signalStream(conn);
      await conn.setRemoteDescription({ type: 'answer', sdp });
      watchStats(conn);
    } catch (err) {
      reconnect(String(err.message || err).trim());
    }
  }

  // Some browsers fire only one of these for a muted autoplaying stream.
  for (const ev of ['playing', 'loadeddata']) video.addEventListener(ev, () => setState('live'));
  video.addEventListener('resize', () => {
    if (video.videoWidth) pill('res', video.videoWidth + '×' + video.videoHeight);
  });

  $('btn-retry').addEventListener('click', start);
  $('btn-full').addEventListener('click', () => {
    if (document.fullscreenElement) document.exitFullscreen();
    else if (stage.requestFullscreen) stage.requestFullscreen();
    else if (video.webkitEnterFullscreen) video.webkitEnterFullscreen(); // iOS Safari
  });
  $('btn-pip').addEventListener('click', () => {
    if (document.pictureInPictureElement) document.exitPictureInPicture();
    else if (video.requestPictureInPicture) video.requestPictureInPicture().catch((e) => log('pip: ' + e.message));
  });
  $('btn-snap').addEventListener('click', () => {
    if (!video.videoWidth) return;
    const c = document.createElement('canvas');
    c.width = video.videoWidth;
    c.height = video.videoHeight;
    c.getContext('2d').drawImage(video, 0, 0);
    const a = document.createElement('a');
    a.download = (name || 'camera') + '-' + new Date().toISOString().replace(/[:.]/g, '-') + '.png';
    a.href = c.toDataURL('image/png');
    a.click();
  });
  video.addEventListener('dblclick', () => $('btn-full').click());

  // "/" focuses the URL field.
  addEventListener('keydown', (e) => {
    if (e.key === '/' && $('url') && document.activeElement.tagName !== 'INPUT') {
      e.preventDefault();
      $('url').focus();
    }
  });

  // Browsers pause background tabs; resume when the tab is visible again.
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden && pc && ['failed', 'disconnected', 'closed'].includes(pc.iceConnectionState)) start();
  });
  start();
})();
