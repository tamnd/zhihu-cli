// Package cli assembles the zhihu command tree from the zhihu domain on top
// of the any-cli/kit framework.
package cli

import (
	"os"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/zhihu-cli/zhihu"
)

// Build metadata, set via -ldflags at release time.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// NewApp assembles the kit application from the zhihu domain.
func NewApp() *kit.App {
	id := zhihu.BaseIdentity()
	id.Version = Version

	app := kit.New(id, kit.WithDefaults(zhihu.Defaults))
	zhihu.Register(app)

	var cookie string
	app.GlobalFlags(func(f *kit.FlagSet) {
		f.StringVar(&cookie, "cookie", "", "Zhihu z_c0 session cookie value (env: ZHIHU_COOKIE)")
	})
	app.Finalize(func(c *kit.Config) {
		if c.Extra == nil {
			c.Extra = map[string]string{}
		}
		ck := cookie
		if ck == "" {
			ck = os.Getenv("ZHIHU_COOKIE")
		}
		if ck != "" {
			c.Extra["cookie"] = ck
		}
	})

	app.AddCommand(newVersionCmd())
	return app
}
