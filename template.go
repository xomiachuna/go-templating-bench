package tbench

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"os"

	"maragu.dev/gomponents"
	"maragu.dev/gomponents/components"
	"maragu.dev/gomponents/html"
)

type StdTemplateEngine struct {
    tmpl *template.Template
}

func NewStdTemplateEngine() *StdTemplateEngine {
    fsys := os.DirFS("template/")
    return &StdTemplateEngine{
        template.Must(template.ParseFS(fsys, "*.html")),
    }
}

var _ TemplateEngine = (*StdTemplateEngine)(nil)

func (e *StdTemplateEngine) RenderOne(w io.Writer, item *Item) error {
    return e.tmpl.ExecuteTemplate(w, "one.html", item)
}

func (e *StdTemplateEngine) RenderMany(w io.Writer, items []Item) error {
    return e.tmpl.ExecuteTemplate(w, "many.html", items)
}

type GomponentsTemplateEngine struct {
    
}


var _ TemplateEngine = (*GomponentsTemplateEngine)(nil)

func gomponentPage(title string, children ...gomponents.Node) gomponents.Node {
    return components.HTML5(
        components.HTML5Props{
            Title: title,
            Language: "en",
            Head: []gomponents.Node{
                html.Meta(gomponents.Attr("charset", "UTF-8")),
                html.Meta(
                    gomponents.Attr("name", "viewport"),
                    gomponents.Attr("content", "width=device-width, initial-scale=1.0"),
                ),
            },
            Body: children,
        },
    )
}

func gomponentsOwner(owner *Owner) []gomponents.Node {
    return []gomponents.Node{
        html.H3(gomponents.Text(fmt.Sprintf("Owner: %s", owner.Name))),
        html.P(gomponents.Text(owner.Title)),
    } 
}

func gomponentItem(item *Item) []gomponents.Node {
    tags := []gomponents.Node{
        gomponents.Text("Tags: "),
    }
    if len(item.Tags) > 0 {
        for _, t := range item.Tags {
            tags = append(tags, html.Span(gomponents.Text(t)))
        }
    } else {
        tags = []gomponents.Node{html.Em(gomponents.Text("No text"))}
    }

    owner := gomponents.Group(gomponentsOwner(&item.Owner))

    return []gomponents.Node{
        html.H2(gomponents.Text(fmt.Sprintf("Item %s", item.Name))),
        html.P(gomponents.Text(fmt.Sprintf("Price: %f", item.Price))),
        html.P(gomponents.Text(fmt.Sprintf("Quantity: %d", item.Quantity))),
        html.P(gomponents.Text(fmt.Sprintf("Category: %s", item.Category))),
        html.P(tags...),
        owner,
    }
}

func gomponentManyItems(items []Item) []gomponents.Node {
    var res []gomponents.Node
    for _, i := range items {
        res = append(res, gomponentItem(&i)...)
    }
    return res
}

func (g *GomponentsTemplateEngine) RenderOne(w io.Writer, item *Item) error {
    itemComp := gomponentItem(item)
    page := gomponentPage("One element", itemComp...) 
    return page.Render(w)
}

func (g *GomponentsTemplateEngine) RenderMany(w io.Writer, items []Item) error {
    itemsComp := gomponentManyItems(items)
    page := gomponentPage("One element", itemsComp...) 
    return page.Render(w)
}


type TemplTemplateEngine struct {

}

var _ TemplateEngine = (*TemplTemplateEngine)(nil)

func (t *TemplTemplateEngine) RenderOne(w io.Writer, item *Item) error {
    c := OneItemPage(item)
    return c.Render(context.Background(), w)
}

func (t *TemplTemplateEngine) RenderMany(w io.Writer, items []Item) error {
    c := ManyItemsPage(items)
    return c.Render(context.Background(), w)
}