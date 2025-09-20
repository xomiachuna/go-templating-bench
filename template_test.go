package tbench_test

import (
	"io"
	"testing"

	tbench "github.com/xomiachuna/go-templating-bench"
)

func BenchmarkStdOne(b *testing.B) {
    t := tbench.NewStdTemplateEngine()
    item := tbench.OneItem()
    for b.Loop() {
        t.RenderOne(io.Discard, item) 
    }
}

func BenchmarkGomponentsOne(b *testing.B) {
    t := tbench.GomponentsTemplateEngine{}
    item := tbench.OneItem()
    for b.Loop() {
        t.RenderOne(io.Discard, item) 
    }
}

func BenchmarkTemplOne(b *testing.B) {
    t := tbench.TemplTemplateEngine{}
    item := tbench.OneItem()
    for b.Loop() {
        t.RenderOne(io.Discard, item) 
    }
}


func BenchmarkStd100(b *testing.B) {
    t := tbench.NewStdTemplateEngine()
    items := tbench.ManyItems(100)
    for b.Loop() {
        t.RenderMany(io.Discard, items) 
    }
}

func BenchmarkGomponents100(b *testing.B) {
    t := tbench.GomponentsTemplateEngine{}
    items := tbench.ManyItems(100)
    for b.Loop() {
        t.RenderMany(io.Discard, items) 
    }
}
func BenchmarkTempl100(b *testing.B) {
    t := tbench.TemplTemplateEngine{}
    items := tbench.ManyItems(100)
    for b.Loop() {
        t.RenderMany(io.Discard, items) 
    }
}

func BenchmarkStd1000(b *testing.B) {
    t := tbench.NewStdTemplateEngine()
    items := tbench.ManyItems(1000)
    for b.Loop() {
        t.RenderMany(io.Discard, items) 
    }
}

func BenchmarkGomponents1000(b *testing.B) {
    t := tbench.GomponentsTemplateEngine{}
    items := tbench.ManyItems(1000)
    for b.Loop() {
        t.RenderMany(io.Discard, items) 
    }
}



func BenchmarkTempl1000(b *testing.B) {
    t := tbench.TemplTemplateEngine{}
    items := tbench.ManyItems(1000)
    for b.Loop() {
        t.RenderMany(io.Discard, items) 
    }
}