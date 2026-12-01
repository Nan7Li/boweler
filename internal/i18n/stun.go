package i18n

// The strings of the switch that blocks STUN, kept apart so that work on
// other parts merges cleanly.

func init() {
	for k, v := range jaSTUN {
		jaTable[k] = v
	}
	for k, v := range hantSTUN {
		hantTable[k] = v
	}
}

var jaSTUN = map[string]string{
	"禁用 STUN":      "STUN をブロック",
	"防止 WebRTC 泄露": "WebRTC による漏洩を防ぐ",
	"拒绝连接 STUN 服务器，网页和应用无法借 WebRTC 拿到真实 IP；需要 TUN 才能拦住浏览器的 UDP。视频和语音通话可能会连不上": "STUN サーバーへの接続を拒否し、Web ページやアプリが WebRTC で本当の IP を知ることを防ぎます。ブラウザーの UDP を止めるには TUN が必要です。ビデオ通話や音声通話がつながらなくなることがあります",
}

var hantSTUN = map[string]string{
	"禁用 STUN":      "禁用 STUN",
	"防止 WebRTC 泄露": "防止 WebRTC 洩露",
	"拒绝连接 STUN 服务器，网页和应用无法借 WebRTC 拿到真实 IP；需要 TUN 才能拦住浏览器的 UDP。视频和语音通话可能会连不上": "拒絕連線 STUN 伺服器，網頁和應用程式無法藉 WebRTC 拿到真實 IP；需要 TUN 才能攔住瀏覽器的 UDP。視訊和語音通話可能會連不上",
}
