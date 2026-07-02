package scaffold

import "embed"

// templatesFS embeds every template layer shipped with the binary.
// "all:" is required so dot_-prefixed files and future dotfiles are included.
//
//go:embed all:templates
var templatesFS embed.FS
