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
	"禁用 STUN": "STUN をブロック",
	"拦下网页用来探测出口地址的 STUN 请求": "Web ページが出口アドレスを調べる STUN リクエストを止めます",
	"需要 TUN":     "TUN が必要",
	"生效中（仅规则模式）": "有効（ルールモードのみ）",
	"规则模式下拦截常见的 STUN 域名和 UDP 端口，局域网和 tailnet 里的不拦。自建在 443 等端口的 STUN 和走 TCP/TLS 的 TURN 拦不到。需要 STUN 的视频和语音通话可能连不上或改走中继；本机当网关时只拦本机自己的流量": "ルールモードで、よく使われる STUN のドメインと UDP ポートをブロックします（LAN と tailnet は除く）。443 番などで動く STUN や TCP/TLS の TURN は止められません。STUN が必要な通話はつながらないか中継経由になることがあります。ゲートウェイとして使うときは、この PC 自身の通信だけをブロックします",
}

var hantSTUN = map[string]string{
	"禁用 STUN": "禁用 STUN",
	"拦下网页用来探测出口地址的 STUN 请求": "攔下網頁用來探測出口位址的 STUN 請求",
	"需要 TUN":     "需要 TUN",
	"生效中（仅规则模式）": "生效中（僅規則模式）",
	"规则模式下拦截常见的 STUN 域名和 UDP 端口，局域网和 tailnet 里的不拦。自建在 443 等端口的 STUN 和走 TCP/TLS 的 TURN 拦不到。需要 STUN 的视频和语音通话可能连不上或改走中继；本机当网关时只拦本机自己的流量": "規則模式下攔截常見的 STUN 網域和 UDP 連接埠，區域網路和 tailnet 裡的不攔。自架在 443 等連接埠的 STUN 和走 TCP/TLS 的 TURN 攔不到。需要 STUN 的視訊和語音通話可能連不上或改走中繼；本機當閘道時只攔本機自己的流量",
}
