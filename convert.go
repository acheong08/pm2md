package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/cozy/prosemirror-go/markdown"
	"github.com/cozy/prosemirror-go/model"
)

// Define a TipTap-compatible schema
var (
	falsy = false

	headingAttrs = map[string]*model.AttributeSpec{
		"level": {Default: 1.0},
	}
	linkAttrs = map[string]*model.AttributeSpec{
		"href":   {},
		"target": {Default: nil},
		"rel":    {Default: nil},
		"class":  {Default: nil},
	}
	textStyleAttrs = map[string]*model.AttributeSpec{
		"color": {Default: nil},
	}
	textAlignAttrs = map[string]*model.AttributeSpec{
		"textAlign": {Default: nil},
	}
)

// TipTapNodes defines the node types used in TipTap documents
var TipTapNodes = []*model.NodeSpec{
	{Key: "doc", Content: "block+"},
	{Key: "paragraph", Content: "inline*", Group: "block", Attrs: textAlignAttrs},
	{Key: "heading", Content: "inline*", Group: "block", Attrs: headingAttrs},
	{Key: "bulletList", Content: "listItem+", Group: "block"},
	{Key: "listItem", Content: "paragraph block*"},
	{Key: "text", Group: "inline"},
	{Key: "hardBreak", Group: "inline", Inline: true},
}

// TipTapMarks defines the mark types used in TipTap documents
var TipTapMarks = []*model.MarkSpec{
	{Key: "bold"},
	{Key: "italic"},
	{Key: "code"},
	{Key: "link", Attrs: linkAttrs, Inclusive: &falsy},
	{Key: "textStyle", Attrs: textStyleAttrs},
}

// TipTapSchema is the schema for TipTap documents
var TipTapSchema, _ = model.NewSchema(&model.SchemaSpec{
	Nodes: TipTapNodes,
	Marks: TipTapMarks,
})

// TipTapSerializer extends the default markdown serializer with TipTap-specific handlers
var TipTapSerializer = markdown.NewSerializer(
	map[string]markdown.NodeSerializerFunc{
		"doc": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			state.RenderContent(node)
		},
		"paragraph": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			state.RenderInline(node)
			state.CloseBlock(node)
		},
		"heading": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			level := getAttrInt(node.Attrs, "level", 1)
			state.Write(strings.Repeat("#", level) + " ")
			state.RenderInline(node)
			state.CloseBlock(node)
		},
		"bulletList": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			state.RenderList(node, "  ", func(_ int) string { return "- " })
		},
		"listItem": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			state.RenderContent(node)
		},
		"text": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			state.Text(*node.Text, true)
		},
		"hardBreak": func(state *markdown.SerializerState, node, parent *model.Node, index int) {
			state.Write("  \n")
		},
	},
	map[string]markdown.MarkSerializerSpec{
		"bold":   {Open: "**", Close: "**", Mixable: true, ExpelEnclosingWhitespace: true},
		"italic": {Open: "*", Close: "*", Mixable: true, ExpelEnclosingWhitespace: true},
		"code":   {Open: "`", Close: "`", NoEscape: true},
		"link": {
			Open: func(state *markdown.SerializerState, mark *model.Mark, parent *model.Node, index int) string {
				return "["
			},
			Close: func(state *markdown.SerializerState, mark *model.Mark, parent *model.Node, index int) string {
				href, _ := mark.Attrs["href"].(string)
				return fmt.Sprintf("](%s)", href)
			},
			Mixable: true,
		},
		// textStyle is ignored (used for colors which markdown doesn't support)
		"textStyle": {Open: "", Close: ""},
	},
)

func getAttrInt(attrs map[string]interface{}, name string, defaultValue int) int {
	value := defaultValue
	switch v := attrs[name].(type) {
	case int:
		value = v
	case float64:
		value = int(v)
	case int64:
		value = int(v)
	}
	return value
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run convert.go <input.json> [output.md]")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Parse JSON into a map
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	// Convert JSON to ProseMirror Node using our schema
	doc, err := model.NodeFromJSON(TipTapSchema, raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error converting to ProseMirror node: %v\n", err)
		os.Exit(1)
	}

	// Serialize to markdown with tight lists (no blank lines between items)
	markdown := TipTapSerializer.Serialize(doc, map[string]interface{}{
		"tightLists": true,
	})

	if len(os.Args) >= 3 {
		outputFile := os.Args[2]
		if err := os.WriteFile(outputFile, []byte(markdown), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Converted %s to %s\n", inputFile, outputFile)
	} else {
		fmt.Print(markdown)
	}
}
