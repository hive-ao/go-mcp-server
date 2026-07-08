// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

// renderMarkdown builds the markdown file body dooray-cli's mdparse package
// expects: a "# subject" heading line followed by the body. mdparse takes
// the whole file as-is, heading included, so subject must lead the content.
func renderMarkdown(subject, body string) string {
	return "# " + subject + "\n\n" + body + "\n"
}
