# Markdown blog

[Back to the `gpp/http` overview](/library/http/).

Mount `http.Blog(contentDir)` to serve Markdown posts without writing route
handlers. The `Blog` and post data references below describe its options,
frontmatter, built-in routes, and template models.

```gpp
class App : http.Server {
    func _afterInit() {
        this.Mount(http.Blog(
            contentDir: "./content",
            title: "Northstar Journal",
            baseURL: "https://example.com",
            stylesheet: "/blog.css",
            pageSize: 10
        ), "/blog")
    }
}

App(PublicDir: "./public", TemplateFiles: []string{"templates/blog.html"}).Listen(8080)
```

Each `.md` file directly inside the content directory starts with YAML
frontmatter. `title` is required; `date`, `slug`, `author`, `tags`,
`description`, `image`, `imageAlt`, and `draft` are optional. `image` should be
a browser-accessible URL, such as a path served by `http.Files`. When present,
it is available to custom templates and appears on built-in pages and in Open
Graph metadata. `imageAlt` supplies accessible text and defaults to the post
title. A missing slug is derived from the title, and a missing date uses the
file modification time:

```yaml
---
title: Building with GPP
date: 2026-11-25
author: Ada Lovelace
image: /building-with-gpp.png
imageAlt: A blue illustration representing a new direction for the project.
tags:
  - gpp
  - language
description: A short summary for search results and social previews.
---

Markdown content goes here.
```

### Blog templates

Blog routes use the server's `Template` or `TemplateFiles` set when a template
matches the request path. Define route templates such as `/blog`,
`/blog/{slug}`, `/blog/search`, `/blog/authors/{author}`, and
`/blog/tags/{tag}`; they receive an `http.BlogPage` value. Named partials in the
same template set can provide the site's shared header, navigation, and footer.
If no route template matches, Blog uses its built-in plain HTML page. A
stylesheet is linked only when the `stylesheet` option is set.

Custom route templates receive the corresponding `BlogPage`, `BlogPost`, and
summary values documented in the generated reference.
The [blog example template](https://github.com/telgatech/gpp/blob/main/build/examples/blog/templates/blog.html)
shows shared site header and footer templates around all five blog page types.

Run the [blog example](https://github.com/telgatech/gpp/tree/main/build/examples/blog)
from the repository root with `(cd examples/blog && gpp run .)`. Its two posts
demonstrate generated author and tag archives as well as search. `gpp run`
executes the application with the caller's working directory, so relative
content directories resolve as expected.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/http`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Blog</code></p>
<div class="api-declaration-description">
<p>Blog is a mountable Markdown blog route group. It loads Markdown posts and
YAML frontmatter when the server starts, then serves index, article, search,
author, tag, and sitemap routes. Files are direct children of ContentDir;
title is required, slug defaults from title, date defaults to file time, and
drafts are omitted. baseURL must be an absolute HTTP or HTTPS URL and is used
for canonical and sitemap links. pageSize controls listing pagination. A
matching server template receives BlogPage; otherwise built-in HTML is used.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>ContentDir</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Title</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>BaseURL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Stylesheet</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>PageSize</code></td>
<td><code>int</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(<br>&nbsp;&nbsp;    contentDir string, title string = "Blog", baseURL string = "",<br>&nbsp;&nbsp;    stylesheet string = "", pageSize int = 10<br>&nbsp;&nbsp;)</code></p>
<div class="api-signature-description">
<p>init configures the content directory, site title, canonical URL, stylesheet URL, and page size.</p>
</div>
</div>
</div>
</div>

### Types

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct BlogPage</code></p>
<div class="api-declaration-description">
<p>BlogPage is the data passed to a matching custom HTML template for a blog route.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Kind</code></td>
<td><code>string</code></td>
<td>Kind is index, post, search, author, or tag.</td>
</tr>
<tr>
<td><code>BasePath</code></td>
<td><code>string</code></td>
<td>BasePath is the mounted blog path prefix.</td>
</tr>
<tr>
<td><code>BaseURL</code></td>
<td><code>string</code></td>
<td>BaseURL is the configured canonical site origin.</td>
</tr>
<tr>
<td><code>SiteTitle</code></td>
<td><code>string</code></td>
<td>SiteTitle is the configured blog title.</td>
</tr>
<tr>
<td><code>Stylesheet</code></td>
<td><code>string</code></td>
<td>Stylesheet is the configured browser-accessible stylesheet URL.</td>
</tr>
<tr>
<td><code>Title</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Description</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>CanonicalURL</code></td>
<td><code>string</code></td>
<td>CanonicalURL is the absolute canonical URL for this page.</td>
</tr>
<tr>
<td><code>Query</code></td>
<td><code>string</code></td>
<td>Query is the search query when Kind is search.</td>
</tr>
<tr>
<td><code>Post</code></td>
<td><code>*BlogPost</code></td>
<td>Post is the article for a post page.</td>
</tr>
<tr>
<td><code>Posts</code></td>
<td><code>[]BlogPostSummary</code></td>
<td>Posts contains summaries for the current index or archive page.</td>
</tr>
<tr>
<td><code>Page</code></td>
<td><code>int</code></td>
<td>Page is the one-based current listing page.</td>
</tr>
<tr>
<td><code>PageSize</code></td>
<td><code>int</code></td>
<td>PageSize is the configured maximum number of summaries per listing page.</td>
</tr>
<tr>
<td><code>Total</code></td>
<td><code>int</code></td>
<td>Total is the number of matching posts before pagination.</td>
</tr>
<tr>
<td><code>PreviousURL</code></td>
<td><code>string</code></td>
<td>PreviousURL and NextURL link to adjacent listing pages when available.</td>
</tr>
<tr>
<td><code>NextURL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct BlogPost</code></p>
<div class="api-declaration-description">
<p>BlogPost is the public data for a rendered blog article. Frontmatter provides
title, date, slug, author, tags, description, image, imageAlt, and draft.
Missing slug comes from title, missing date comes from file modification
time, and missing imageAlt defaults to title. Body is rendered Markdown HTML
with raw HTML disabled.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Title</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Date</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Slug</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Author</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>AuthorURL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Tags</code></td>
<td><code>[]BlogTag</code></td>
<td></td>
</tr>
<tr>
<td><code>Description</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Image</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>ImageAlt</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Body</code></td>
<td><code>htmltemplate.HTML</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct BlogPostSummary</code></p>
<div class="api-declaration-description">
<p>BlogPostSummary is a post entry used in blog indexes and archives.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Title</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>URL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Date</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Author</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>AuthorURL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Tags</code></td>
<td><code>[]BlogTag</code></td>
<td></td>
</tr>
<tr>
<td><code>Description</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Image</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>ImageAlt</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct BlogTag</code></p>
<div class="api-declaration-description">
<p>BlogTag is a tag label and its archive URL.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Name</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>URL</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<!-- generated-library-api:end -->
