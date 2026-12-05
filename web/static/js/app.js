// RTSPtoWebRTC player: asks the server which tracks the stream has, sends a
// WebRTC offer and plays the answer. Reconnects when the connection drops.
(() => {
  const video = document.getElementById('video');
  const logBox = document.getElementById('log');
  const base = '/stream/';
  const name = encodeURIComponent(window.STREAM);
  let pc = null;
  let retry = null;

  const log = (msg) => {
    logBox.textContent += new Date().toLocaleTimeString() + ' ' + msg + '\n';
  };

  const reconnect = (why) => {
    if (retry) return;
    log(why + ', reconnecting in 3s');
    retry = setTimeout(() => { retry = null; start(); }, 3000);
  };

  async function start() {
    if (pc) pc.close();
    const conn = new RTCPeerConnection({ iceServers: window.ICE_SERVERS || [] });
    pc = conn;
    const media = new MediaStream();
    video.srcObject = media;
    conn.ontrack = (e) => { media.addTrack(e.track); log(e.track.kind + ' track'); };
    conn.oniceconnectionstatechange = () => {
      if (conn !== pc) return;
      log(conn.iceConnectionState);
      if (conn.iceConnectionState === 'failed' || conn.iceConnectionState === 'disconnected') {
        reconnect('connection ' + conn.iceConnectionState);
      }
    };
    try {
      const res = await fetch(base + 'codec/' + name);
      if (!res.ok) throw new Error(await res.text());
      const tracks = await res.json();
      for (const t of tracks) conn.addTransceiver(t.Type, { direction: 'sendrecv' });

      const offer = await conn.createOffer();
      await conn.setLocalDescription(offer);
      const answer = await fetch(base + 'receiver/' + name, {
        method: 'POST',
        body: new URLSearchParams({ suuid: window.STREAM, data: btoa(conn.localDescription.sdp) }),
      });
      const body = await answer.text();
      if (!answer.ok) throw new Error(body);
      await conn.setRemoteDescription({ type: 'answer', sdp: atob(body) });
    } catch (err) {
      reconnect('error: ' + err.message.trim());
    }
  }

  // Browsers pause background tabs; resume when the tab is visible again.
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden && pc && ['failed', 'disconnected', 'closed'].includes(pc.iceConnectionState)) start();
  });
  start();
})();
