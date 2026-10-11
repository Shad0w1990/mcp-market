package frontend

import "embed"

// Assets embeds the built distribution files of the frontend.
// The presence of a tracked placeholder in dist/ ensures clean git clones compile without prior npm build.
//
//go:embed all:dist
var Assets embed.FS
