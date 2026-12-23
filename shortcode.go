//stability:spec v0.1

package vjext

// ShortcodeHook is the hook that converts shortcodes.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const ShortcodeHook = "shortcode"

// Formats of a shortcode's output.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// MarkdownFormat goes into the page as it is. It may contain HTML and
	// Hugo shortcodes.
	//
	// Contract: inherit
	MarkdownFormat = "markdown"
	// HTMLFormat is converted to Markdown with the rest of the post, and
	// shortcodes inside it are converted too.
	//
	// Contract: inherit
	HTMLFormat = "html"
)

// ShortcodeRequest is one shortcode in one post, and what earlier stages of
// the pipeline made of it. Valjean's own converter is the first stage.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type ShortcodeRequest struct {
	// Name, Attributes, Values, Content and Source are the original
	// shortcode. They are the same for every stage.
	//
	// Contract: inherit
	Name string `json:"name"`
	// Attributes are the name=value attributes, with names in lower case.
	//
	// Contract: inherit
	Attributes map[string]string `json:"attributes"`
	// Values are the attributes without a name, as in [video wide "a.mp4"].
	//
	// Contract: inherit
	Values []string `json:"values"`
	// Content is the text between [name] and [/name], as WordPress stored it.
	//
	// Contract: inherit
	Content string `json:"content"`
	// Source is the whole shortcode, tags included.
	//
	// Contract: inherit
	Source string `json:"source"`
	// Output is what earlier stages made of it, empty when none did.
	//
	// Contract: inherit
	Output string `json:"output"`
	// Format is Output's format.
	//
	// Contract: inherit
	Format string `json:"format"`
	// ChangedBy names the stages that changed Output, in order. Valjean's own
	// converter is "valjean".
	//
	// Contract: inherit
	ChangedBy []string `json:"changed_by"`
	// Post is the post the shortcode is in.
	//
	// Contract: inherit
	Post Post `json:"post"`
}

// Post identifies a WordPress post.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Post struct {
	// Contract: inherit
	ID int `json:"id"`
	// Type is the post type, such as post or page.
	//
	// Contract: inherit
	Type string `json:"type"`
}

// ShortcodeResponse is a stage's answer. The zero value means unchanged.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type ShortcodeResponse struct {
	// Changed is false when the stage leaves the output as it was.
	//
	// Contract: inherit
	Changed bool `json:"changed"`
	// Output replaces the output so far. Empty counts as unchanged, because a
	// shortcode with no output counts as not converted and stays in the page;
	// to remove one, return an HTML comment.
	//
	// Contract: inherit
	Output string `json:"output,omitempty"`
	// Format is Output's format; empty means MarkdownFormat.
	//
	// Contract: inherit
	Format string `json:"format,omitempty"`
}

// Markdown is the response that replaces the output with Markdown.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Markdown(output string) ShortcodeResponse {
	return ShortcodeResponse{Changed: true, Output: output, Format: MarkdownFormat}
}

// HTML is the response that replaces the output with HTML for Valjean to
// convert.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func HTML(output string) ShortcodeResponse {
	return ShortcodeResponse{Changed: true, Output: output, Format: HTMLFormat}
}

// Unchanged is the response that leaves the output as it was.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Unchanged() ShortcodeResponse {
	return ShortcodeResponse{Format: MarkdownFormat}
}
