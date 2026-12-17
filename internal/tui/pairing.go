// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"fmt"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/qr"
)

// addMobile is the account add form's subject that pairs the tix mobile app.
const addMobile = "the mobile app"

// PairingQR draws a pairing link as a terminal QR code, or says why it was
// not drawn, on the terms EnrolmentQR draws an enrolment.
func PairingQR(link string, colour bool, width, height int) ([]string, string) {
	if link == "" {
		return nil, "this server has no public address, so there is nothing to scan; " +
			"run tix pair --public-url URL, or set server.public_url"
	}
	symbol, err := qr.Encode(link)
	if err != nil {
		return nil, "the link will not fit in a scannable code; open it on the phone instead"
	}
	if !colour {
		return nil, "this terminal gets no colour, so no scannable code is drawn; open the link on the phone"
	}
	lines := strings.Split(strings.TrimSuffix(symbol.Terminal(), "\n"), "\n")
	needW := symbol.Size() + 2*qr.QuietZone + 2
	needH := len(lines) + pairingTextLines
	if width < needW || height < needH {
		return nil, fmt.Sprintf("a scannable code needs a terminal at least %dx%d; open the link on the phone, "+
			"or enlarge the terminal", needW, needH+ChromeHeight)
	}
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	return lines, ""
}

// pairingTextLines is what the pairing screen draws besides the code.
const pairingTextLines = 6

// PairingView renders a pairing: the code where one could be drawn, and
// always the link as text, so pairing never depends on the code.
func PairingView(p core.IssuedPairing, code []string, note string, style output.TimeStyle) []AccountLine {
	out := []AccountLine{{Text: "connect the mobile app:", Heading: true}}
	for _, l := range code {
		out = append(out, AccountLine{Text: l, Raw: true})
	}
	if p.Link != "" {
		out = append(out, accountAttr("link", p.Link))
	}
	out = append(out, accountAttr("works once", "until "+style.Format(p.ExpiresAt)))
	if note != "" {
		out = append(out, AccountLine{Text: "  " + note, Dim: true})
	}
	return append(out,
		AccountLine{Text: "  scan it with the tix app; it signs the app in as @" + p.ActorHandle +
			", asking for your second factor where you have one.", Dim: true},
		AccountLine{Text: "  esc closes this; the code is not shown again.", Dim: true})
}
