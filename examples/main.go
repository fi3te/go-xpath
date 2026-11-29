package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/fi3te/go-xpath"
)

func main() {
	doc, _ := html.Parse(strings.NewReader(`
		<html><body>
			<div id="main" class="container box">
				<p class="text first">A</p>
				<p class="text">B</p>
				<span data-x="1" class="text">C</span>
			</div>
		</body></html>
	`))

	// Wrap the *html.Node once, then query. Because HTML returns HTMLNode,
	// T is inferred as HTMLNode and the results are typed []HTMLNode / HTMLNode.
	root := xpath.HTMLNode{N: doc}

	// All <p> elements anywhere in the document.
	paras, _ := xpath.FindNodes(root, "//p")
	fmt.Println(len(paras)) // 2

	// The first matching node in document order.
	main, _ := xpath.FindFirstNode(root, "//div#main")
	fmt.Println(main.ElementName()) // "div"

	// Every <span> whose data-x attribute equals "1".
	spans, _ := xpath.FindNodes(root, "//span[@data-x='1']")
	fmt.Println(len(spans)) // 1

	// Second <p> directly inside every matching <div>.
	second, _ := xpath.FindNodes(root, "//div/p[2]")
	fmt.Println(len(second)) // 1

	// The text nodes directly inside every <p>.
	texts, _ := xpath.FindNodes(root, "//p/text()")
	fmt.Println(len(texts))             // 2
	fmt.Println(texts[0].TextContent()) // "A"

	doc = getExampleComContent()
	root = xpath.HTMLNode{N: doc}

	// The page's <title> is the stable "Example Domain".
	titles, _ := xpath.FindNodes(root, "//title")
	if len(titles) > 0 {
		fmt.Printf("title: %q\n", titles[0].TextContent()) // "Example Domain"
	}

	// The single paragraph describing the purpose of the domain.
	paras, _ = xpath.FindNodes(root, "//p")
	fmt.Printf("paragraphs: %d\n", len(paras)) // 1
	if len(paras) > 0 {
		fmt.Printf("first paragraph starts with: %q\n",
			paras[0].TextContent()[:11]) // "This domain"
	}
}

func getExampleComContent() *html.Node {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://example.com/")
	if err != nil {
		panic("GET example.com: " + err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("GET example.com: unexpected status %s", resp.Status))
	}

	pageDoc, err := html.Parse(resp.Body)
	if err != nil {
		panic("html.Parse: " + err.Error())
	}
	return pageDoc
}
