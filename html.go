package main

import (
	"fmt"
	"regexp"
	"strings"
)

// htmlToText converts HTML to plain text for terminal display
func htmlToText(html string) string {
	// Remove script and style tags
	html = removeTags(html, `(?s)<script[^>]*>.*?</script>`)
	html = removeTags(html, `(?s)<style[^>]*>.*?</style>`)

	// Handle block elements
	html = handleBlockElements(html)

	// Handle list items
	liRe := regexp.MustCompile(`(?i)<li[^>]*>`)
	html = liRe.ReplaceAllString(html, "\n  • ")

	// Handle links
	html = handleLinks(html)

	// Handle inline formatting
	html = handleBold(html)
	html = handleItalic(html)
	html = handleCodeBlocks(html)
	html = handleInlineCode(html)

	// Remove remaining HTML tags
	tagRe := regexp.MustCompile(`<[^>]+>`)
	html = tagRe.ReplaceAllString(html, "")

	// Decode HTML entities
	html = decodeHTMLEntities(html)

	// Remove member URLs
	memberURLRe := regexp.MustCompile(`\s*\(?/member/[^)]+\)?`)
	html = memberURLRe.ReplaceAllString(html, "")

	// Clean up whitespace
	return cleanWhitespace(html)
}

// removeTags removes HTML tags matching a pattern
func removeTags(html, pattern string) string {
	re := regexp.MustCompile(pattern)
	return re.ReplaceAllString(html, "")
}

// handleBlockElements adds newlines around block elements
func handleBlockElements(html string) string {
	blockTags := []string{"p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "li", "br"}
	for _, tag := range blockTags {
		closeRe := regexp.MustCompile(`(?i)</` + tag + `>`)
		openRe := regexp.MustCompile(`(?i)<` + tag + `[^>]*>`)
		html = closeRe.ReplaceAllString(html, "\n")
		html = openRe.ReplaceAllString(html, "\n")
	}
	return html
}

// handleLinks converts HTML links to text
func handleLinks(html string) string {
	linkRe := regexp.MustCompile(`(?i)<a[^>]+href=["']([^"']*)["'][^>]*>(.*?)</a>`)
	return linkRe.ReplaceAllStringFunc(html, func(match string) string {
		submatches := linkRe.FindStringSubmatch(match)
		if len(submatches) == 3 {
			text := submatches[2]
			url := submatches[1]
			// Keep only @username for mention links
			if strings.HasPrefix(text, "@") && strings.HasPrefix(url, "/member/") {
				return text
			}
			if text != url {
				return fmt.Sprintf("%s (%s)", text, url)
			}
			return text
		}
		return match
	})
}

// handleBold converts bold tags to markdown-style bold
func handleBold(html string) string {
	boldRe := regexp.MustCompile(`(?i)<(strong|b)[^>]*>(.*?)</(strong|b)>`)
	return boldRe.ReplaceAllString(html, "*$2*")
}

// handleItalic converts italic tags to markdown-style italic
func handleItalic(html string) string {
	italicRe := regexp.MustCompile(`(?i)<(em|i)[^>]*>(.*?)</(em|i)>`)
	return italicRe.ReplaceAllString(html, "_$2_")
}

// handleCodeBlocks converts pre/code blocks to markdown-style code blocks
func handleCodeBlocks(html string) string {
	codeBlockRe := regexp.MustCompile(`(?i)<pre[^>]*>(.*?)</pre>`)
	return codeBlockRe.ReplaceAllStringFunc(html, func(match string) string {
		content := codeBlockRe.FindStringSubmatch(match)
		if len(content) > 1 {
			tagRe := regexp.MustCompile(`<[^>]+>`)
			cleaned := tagRe.ReplaceAllString(content[1], "")
			return "\n```\n" + strings.TrimSpace(cleaned) + "\n```\n"
		}
		return match
	})
}

// handleInlineCode converts inline code tags to markdown-style inline code
func handleInlineCode(html string) string {
	inlineCodeRe := regexp.MustCompile(`(?i)<code[^>]*>(.*?)</code>`)
	return inlineCodeRe.ReplaceAllString(html, "`$1`")
}

// decodeHTMLEntities decodes common HTML entities
func decodeHTMLEntities(html string) string {
	replacements := map[string]string{
		"&nbsp;": " ",
		"&amp;":  "&",
		"&lt;":   "<",
		"&gt;":   ">",
		"&quot;": "\"",
		"&#39;":  "'",
	}
	for entity, char := range replacements {
		html = strings.ReplaceAll(html, entity, char)
	}
	return html
}

// cleanWhitespace cleans up whitespace in the text
func cleanWhitespace(html string) string {
	// Replace multiple newlines with double newline
	multiNewlineRe := regexp.MustCompile(`\n{3,}`)
	html = multiNewlineRe.ReplaceAllString(html, "\n\n")

	// Remove leading/trailing whitespace from each line
	lines := strings.Split(html, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	html = strings.Join(lines, "\n")

	return strings.TrimSpace(html)
}
