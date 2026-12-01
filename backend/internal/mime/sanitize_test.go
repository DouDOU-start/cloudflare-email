package mime

import (
	"strings"
	"testing"
)

func TestStripTrackingPixels(t *testing.T) {
	input := `<div>
		<img alt="Claude" src="https://claude.ai/images/email/claude_logo_chip.png" width="112" height="33">
		<a clicktracking="off" href="https://claude.ai/magic-link#abc123:bGV0Z29AbWludG5pZG8uY2M=">Sign in</a>
		<img src="https://url8792.mail.anthropic.com/wf/open?upn=u001.uRryD2jY" alt="" width="1" height="1" border="0" style="height:1px !important;width:1px !important;"/>
		<img src="https://example.com/tiny.gif" width="1" height="1" />
		<img src="https://example.com/hidden.png" style="display:none" />
		<img src="data:image/png;base64,iVBORw0KGgo=" width="1" height="1" />
	</div>`

	got := StripTrackingPixels(input)

	if strings.Contains(got, "url8792.mail.anthropic.com/wf/open") {
		t.Fatalf("expected SendGrid open tracking pixel to be stripped, got: %s", got)
	}
	if strings.Contains(got, "tiny.gif") {
		t.Fatalf("expected 1x1 remote image to be stripped, got: %s", got)
	}
	if strings.Contains(got, "hidden.png") {
		t.Fatalf("expected display:none remote image to be stripped, got: %s", got)
	}
	if !strings.Contains(got, "claude_logo_chip.png") {
		t.Fatalf("expected normal visible image to remain, got: %s", got)
	}
	if !strings.Contains(got, "https://claude.ai/magic-link#abc123:bGV0Z29AbWludG5pZG8uY2M=") {
		t.Fatalf("expected magic link to remain intact, got: %s", got)
	}
	if !strings.Contains(got, "data:image/png;base64") {
		t.Fatalf("expected inline data: URI image to remain intact, got: %s", got)
	}
}
