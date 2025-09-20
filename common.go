package tbench

import (
	"fmt"
	"io"
	"math/rand"
)

type Owner struct {
    Name string
    Title string
}

type Item struct {
    Name string
    Price float32
    Quantity uint
    Category string
    Tags []string
    Owner Owner
}

func OneItem() *Item {
    return &Item{
        Name: "lorem-ipsum",
        Price: 42,
        Quantity: 69,
        Owner: Owner{
            Name: "noneya",
            Title: "bidniss",
        },
        Category: "vaporware",
        Tags: []string{"slop", "ai-generated"},
    }
}

func ManyItems(n int) []Item {
    rand.Int()
    res := make([]Item, n)
    for i := range(n) {
        res[i] = Item{
            Name: fmt.Sprintf("lorem-ipsum-%d", rand.Int()),
            Price: rand.Float32(),
            Quantity: uint(rand.Uint32()),
            Owner: Owner{
                Name: fmt.Sprintf("noneya-%d", rand.Int()),
                Title: "bidniss",
            },
            Category: "vaporware",
            Tags: []string{"slop", "ai-generated"},
        }
    }
    return res
}

type TemplateEngine interface {
    RenderOne(io.Writer, *Item) error
    RenderMany(io.Writer, []Item) error
}
