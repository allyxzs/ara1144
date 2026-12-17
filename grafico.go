package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the descending weekly volume-cap staircase of the demo
// plan (pink to violet), deterministic byte-for-byte.
func ChartSVG(plan Plan) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Weekly volume cap staircase, descending">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#160a1e"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fdf2f8">ARA 1144 — Weekly volume cap (%), stepping down</text>` + "\n")
	colors := []string{"#f472b6", "#ec4899", "#e879f9", "#d946ef", "#c084fc", "#a855f7", "#8b5cf6", "#7c3aed", "#6d28d9", "#5b21b6", "#4c1d95", "#3b0764"}
	n := len(plan.Weeks)
	slot := 760.0 / float64(n)
	for i, w := range plan.Weeks {
		x := 60 + float64(i)*slot
		h := float64(w.VolumeCapPct) / 100 * 300
		y := 390 - h
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="10" fill="%s"/>`, x, y, slot-14, h, colors[i%len(colors)]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%d%%</text>`, x+4, y-10, w.VolumeCapPct))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="416" font-family="monospace" font-size="14" fill="#f9a8d4">W%d</text>`+"\n", x+4, w.Week))
		if w.Milestone {
			b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="70" r="7" fill="#facc15"/>`, x+slot/2-7))
		}
	}
	b.WriteString(`<line x1="40" y1="390" x2="840" y2="390" stroke="#f472b6" stroke-width="2" opacity="0.6"/>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
