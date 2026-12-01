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
	"导入的配置 + bowel 的规则（增强模式）":   "インポートした設定 + bowel のルール（強化モード）",
	"导入的配置里拦截 STUN 的规则：":        "インポートした設定の STUN をブロックするルール：",
	"这些规则不全，增强模式会再加上 bowel 的规则": "これらのルールは不完全です。強化モードで bowel のルールを追加します",
	"增强模式":     "強化モード",
	"导入的配置已自带": "インポートした設定に含まれています",
	"禁用 STUN":  "STUN をブロック",
	"拦下网页用来探测出口地址的 STUN 请求": "Web ページが出口アドレスを調べる STUN リクエストを止めます",
	"需要 TUN":     "TUN が必要",
	"生效中（仅规则模式）": "有効（ルールモードのみ）",
	"拦常见的 STUN 域名和 UDP 端口，局域网和 tailnet 除外。443 端口的 STUN 和 TCP 的 TURN 拦不到，部分通话会改走中继；当网关时只拦本机": "よく使われる STUN のドメインと UDP ポートをブロックします（LAN と tailnet は除く）。443 番の STUN や TCP の TURN は止められず、一部の通話は中継経由になります。ゲートウェイ時はこの PC だけが対象です",
}

var hantSTUN = map[string]string{
	"导入的配置 + bowel 的规则（增强模式）":   "匯入的設定 + bowel 的規則（增強模式）",
	"导入的配置里拦截 STUN 的规则：":        "匯入的設定裡攔截 STUN 的規則：",
	"这些规则不全，增强模式会再加上 bowel 的规则": "這些規則不全，增強模式會再加上 bowel 的規則",
	"增强模式":     "增強模式",
	"导入的配置已自带": "匯入的設定已內建",
	"禁用 STUN":  "禁用 STUN",
	"拦下网页用来探测出口地址的 STUN 请求": "攔下網頁用來探測出口位址的 STUN 請求",
	"需要 TUN":     "需要 TUN",
	"生效中（仅规则模式）": "生效中（僅規則模式）",
	"拦常见的 STUN 域名和 UDP 端口，局域网和 tailnet 除外。443 端口的 STUN 和 TCP 的 TURN 拦不到，部分通话会改走中继；当网关时只拦本机": "攔常見的 STUN 網域和 UDP 連接埠，區域網路和 tailnet 除外。443 連接埠的 STUN 和 TCP 的 TURN 攔不到，部分通話會改走中繼；當閘道時只攔本機",
}
