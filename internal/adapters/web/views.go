package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/domain"
)

// page is what every page's chrome shows.
type page struct {
	Title   string
	AppName string
	User    *domain.User // nil for a guest
	CSRF    string
	Flash   string
	Path    string
}

// page returns the chrome of the page titled title, taking the flash
// message, which is shown once.
func (s *Server) page(c fiber.Ctx, title string) page {
	return page{Title: title, AppName: s.AppName, User: currentUser(c), CSRF: csrfToken(c), Path: c.Path(), Flash: takeFlash(c)}
}

// csrfToken is the token the page's forms and htmx requests send back.
func csrfToken(c fiber.Ctx) string {
	token, _ := c.Locals("csrf").(string)
	return token
}

// render answers with a page or, for htmx to swap in, a part of one. It
// renders in full first: an error midway sends no half page.
func render(c fiber.Ctx, view templ.Component) error {
	var buf bytes.Buffer
	if err := view.Render(c.Context(), &buf); err != nil {
		return err
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Type("html", "utf-8")
	return c.Send(buf.Bytes())
}

// assetVersions maps each embedded static file to a hash of its content, so
// its URL changes with it and browsers never run a stale cached copy.
var assetVersions = sync.OnceValue(func() map[string]string {
	versions := map[string]string{}
	err := fs.WalkDir(staticFS, "static", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := staticFS.ReadFile(name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		versions[strings.TrimPrefix(name, "static/")] = hex.EncodeToString(sum[:4])
		return nil
	})
	if err != nil {
		panic(err) // the files are in the binary: it can't happen
	}
	return versions
})

// asset returns the URL of a static file, versioned by its content.
func asset(name string) string {
	version, ok := assetVersions()[name]
	if !ok {
		panic("no static file " + name)
	}
	return "/static/" + name + "?v=" + version
}

// csrfHeaders is the hx-headers of every page: htmx sends the token with each
// request.
func csrfHeaders(token string) string { return `{"` + csrfHeader + `": "` + token + `"}` }

func date(t time.Time) string { return t.Local().Format("02/01/2006 à 15:04") }
