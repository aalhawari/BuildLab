package templates

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type Renderer struct {
	root string
}

func NewRenderer(root string) Renderer {
	return Renderer{root: root}
}

func (r Renderer) HTML(c *gin.Context, page string, data gin.H) {
	funcs := template.FuncMap{
		"dict": func(values ...any) map[string]any {
			result := map[string]any{}
			for i := 0; i+1 < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					continue
				}
				result[key] = values[i+1]
			}
			return result
		},
	}

	tpl, err := template.New("base").Funcs(funcs).ParseGlob(filepath.Join(r.root, "components", "*.tmpl"))
	if err != nil {
		c.String(http.StatusInternalServerError, fmt.Sprintf("template error: %v", err))
		return
	}

	tpl, err = tpl.ParseFiles(
		filepath.Join(r.root, "layouts", "base.tmpl"),
		filepath.Join(r.root, "pages", page+".tmpl"),
	)
	if err != nil {
		c.String(http.StatusInternalServerError, fmt.Sprintf("template error: %v", err))
		return
	}

	c.Status(http.StatusOK)
	if err := tpl.ExecuteTemplate(c.Writer, "base", data); err != nil {
		c.String(http.StatusInternalServerError, fmt.Sprintf("render error: %v", err))
	}
}
