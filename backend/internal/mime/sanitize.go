package mime

import (
	"regexp"
	"strings"
)

var (
	imgTagPattern     = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	imgSrcAttrPattern = regexp.MustCompile(`(?is)\bsrc\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	imgWidthTiny      = regexp.MustCompile(`(?is)(?:\bwidth\s*=\s*["']?\s*[01](?:px)?\s*["']?|\bwidth\s*:\s*[01](?:px)?\b)`)
	imgHeightTiny     = regexp.MustCompile(`(?is)(?:\bheight\s*=\s*["']?\s*[01](?:px)?\s*["']?|\bheight\s*:\s*[01](?:px)?\b)`)
	imgHiddenStyle    = regexp.MustCompile(`(?is)\b(?:display\s*:\s*none|visibility\s*:\s*hidden|opacity\s*:\s*0(?:\.0+)?(?:\s*!important)?\s*[;"'])\b`)
	trackingSrcHint   = regexp.MustCompile(`(?i)(?:/wf/open\b|/track/open\b|/open\?(?:[^"']*&)?(?:upn|id|token|uid)=|awstrack\.me/I0/|mandrillapp\.com/track/open|list-manage\.com/track/open|sendgrid\.net/wf/open|/email-open\b|/pixel(?:\.gif|\.png|\?)|/beacon(?:\.gif|\.png|\?))`)
)

// StripTrackingPixels removes hidden/1x1 open-tracking pixel <img> tags from HTML email bodies
// while preserving visible images and leaving raw stored .eml files untouched.
func StripTrackingPixels(htmlBody string) string {
	if htmlBody == "" {
		return htmlBody
	}
	return imgTagPattern.ReplaceAllStringFunc(htmlBody, func(tag string) string {
		if isTrackingPixelImg(tag) {
			return ""
		}
		return tag
	})
}

func isTrackingPixelImg(tag string) bool {
	src := extractImgSrc(tag)
	srcLower := strings.ToLower(strings.TrimSpace(src))
	if srcLower == "" || strings.HasPrefix(srcLower, "data:") || strings.HasPrefix(srcLower, "cid:") {
		return false
	}
	if trackingSrcHint.MatchString(srcLower) {
		return true
	}
	if imgWidthTiny.MatchString(tag) && imgHeightTiny.MatchString(tag) {
		return true
	}
	if imgHiddenStyle.MatchString(tag) && (strings.HasPrefix(srcLower, "http://") || strings.HasPrefix(srcLower, "https://")) {
		return true
	}
	return false
}

func extractImgSrc(tag string) string {
	m := imgSrcAttrPattern.FindStringSubmatch(tag)
	if len(m) < 4 {
		return ""
	}
	for i := 1; i <= 3; i++ {
		if m[i] != "" {
			return m[i]
		}
	}
	return ""
}
