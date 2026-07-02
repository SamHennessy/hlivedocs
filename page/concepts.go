package page

import l "github.com/SamHennessy/hlive"

func Concepts() *l.Page {
	page := l.NewPage()

	DocPage(page, "HLive - Concepts", "Concepts", "/concepts",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Concepts"),
			l.T("p", l.Class("page-subtitle"), "The vocabulary and mental model behind HLive's server-side virtual DOM."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tag"},
			l.T("h2", "Tag"),
			l.T("p",
				"A static HTML tag. A Tag has a name (e.g., a ", l.T("code", l.Class("inline-code"), "<p></p>"), "'s name is ",
				l.T("code", l.Class("inline-code"), "p"), "). A Tag can have zero or more Attributes. A Tag can have child Tags nested "+
					"inside it. A Tag may be Void, which means it doesn't have a closing tag (e.g., ", l.T("code", l.Class("inline-code"), "<hr>"),
				"). Void tags can't have child Tags.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "attribute"},
			l.T("h2", "Attribute"),
			l.T("p",
				"An Attribute has a name and a value (e.g., ", l.T("code", l.Class("inline-code"), `href="https://example.com"`),
				" or ", l.T("code", l.Class("inline-code"), `disabled=""`), ").",
			),

			l.T("h3", l.Attrs{"id": "css-classes"}, "CSS Classes"),
			l.T("p",
				"The HLive implementation of Tag has an optional special way to work with the ", l.T("code", l.Class("inline-code"), "class"),
				" attribute. These types are all designed to make toggling CSS classes on and off easy.",
			),
			l.T("p",
				"HLive's ", l.T("code", l.Class("inline-code"), "ClassBool"), " is a ", l.T("code", l.Class("inline-code"), "map[string]bool"),
				" type. The key is a CSS class, and the value enables the class for rendering if true. This allows you to turn a class on "+
					"and off (e.g. ", l.T("code", l.Class("inline-code"), `l.ClassBool{"foo": true, "bar": true, "fizz": true}`), "). The order "+
					"of the class names in a single ", l.T("code", l.Class("inline-code"), "ClassBool"), " is NOT respected. If the order of class "+
					"names is significant, you can add them as separate ", l.T("code", l.Class("inline-code"), "ClassBool"), " elements, and the "+
					"order will be respected. You can add new ", l.T("code", l.Class("inline-code"), "ClassBool"), " elements with the same class "+
					"name, and the original ", l.T("code", l.Class("inline-code"), "ClassBool"), " element will be updated.",
			),
			l.T("p",
				"Even better is ", l.T("code", l.Class("inline-code"), "Class"), ", a string type that converts into a ", l.T("code", l.Class("inline-code"), "ClassBool"),
				" (e.g. ", l.T("code", l.Class("inline-code"), `l.Class("foo bar fizz")`), "). The order of the class names is respected. Each class "+
					"can still be turned off individually using a ", l.T("code", l.Class("inline-code"), "ClassBool"), " of the ", l.T("code", l.Class("inline-code"), "ClassOff"),
				" string type.",
			),
			l.T("p",
				l.T("code", l.Class("inline-code"), "ClassList"), " and ", l.T("code", l.Class("inline-code"), "ClassListOff"),
				" are string slices that will enable or disable, respectively, CSS classes (e.g. ", l.T("code", l.Class("inline-code"), `l.ClassList{"foo", "bar", "fizz"}`), ").",
			),

			l.T("h3", l.Attrs{"id": "style-attribute"}, "Style Attribute"),
			l.T("p", "The HLive implementation of Tag has an optional special way to work with the ", l.T("code", l.Class("inline-code"), "style"), " attribute."),
			l.T("p",
				"HLive's ", l.T("code", l.Class("inline-code"), "Style"), " is a ", l.T("code", l.Class("inline-code"), "map[string]interface{}"),
				" type. The key is the CSS style rule, and the value is the value of the rule. The value can be a ", l.T("code", l.Class("inline-code"), "string"),
				" or ", l.T("code", l.Class("inline-code"), "nil"), ". If ", l.T("code", l.Class("inline-code"), "nil"), ", the style rule gets removed.",
			),
			l.T("p",
				"The order of the style rules in a single ", l.T("code", l.Class("inline-code"), "Style"), " is NOT respected. If the order of "+
					"rules is significant, you can add them as separate ", l.T("code", l.Class("inline-code"), "Style"), " elements, and the order "+
					"will be respected.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tag-children"},
			l.T("h2", "Tag Children"),
			l.T("p", l.T("code", l.Class("inline-code"), "Tag"), " has ", l.T("code", l.Class("inline-code"), "func GetNodes() *l.NodeGroup"), ". This returns the children a ", l.T("code", l.Class("inline-code"), "Tag"), " has."),
			l.T("p",
				"This function is called many times, and not always when it's time to render. Calls to ", l.T("code", l.Class("inline-code"), "GetNodes"),
				" must be ", l.T("a", l.Attrs{"href": "https://en.wikipedia.org/wiki/Deterministic_algorithm", "target": "_blank", "rel": "noopener noreferrer"}, "deterministic"),
				". If you've not made a change to the ", l.T("code", l.Class("inline-code"), "Tag"), ", the output is expected to be the same.",
			),
			l.T("p", "This function should not get or change data. For example, no calls to a remote API or database should happen in this function."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "components"},
			l.T("h2", "Components"),
			l.T("p", "A ", l.T("code", l.Class("inline-code"), "Component"), " wraps a ", l.T("code", l.Class("inline-code"), "Tag"), ". It adds the ability to bind events that primarily happen in the browser to itself."),

			l.T("h3", l.Attrs{"id": "eventbinding"}, "EventBinding"),
			l.T("p", "An ", l.T("code", l.Class("inline-code"), "EventBinding"), " is a combination of an ", l.T("code", l.Class("inline-code"), "EventType"), " (e.g., click, focus, mouseenter), with a ", l.T("code", l.Class("inline-code"), "Component"), " and an ", l.T("code", l.Class("inline-code"), "EventHandler"), "."),

			l.T("h3", l.Attrs{"id": "eventhandler"}, "EventHandler"),
			l.T("p", "The ", l.T("code", l.Class("inline-code"), "EventHandler"), " is a ", l.T("code", l.Class("inline-code"), "func(ctx context.Context, e Event)"), " type."),
			l.T("p", "These handlers are where you can fetch data from remote APIs or databases."),
			l.T("p", "Depending on the ", l.T("code", l.Class("inline-code"), "EventType"), " you'll have data in the ", l.T("code", l.Class("inline-code"), "Event"), " parameter."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "node"},
			l.T("h2", "Node"),
			l.T("p",
				"A Node is something that can be rendered into an HTML tag. For example, a string, ", l.T("code", l.Class("inline-code"), "Tag"),
				", or ", l.T("code", l.Class("inline-code"), "Component"), ". An ", l.T("code", l.Class("inline-code"), "Attribute"),
				" is not a Node, as it can't be rendered to a complete HTML tag.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "element"},
			l.T("h2", "Element"),
			l.T("p",
				"An Element is anything associated with a ", l.T("code", l.Class("inline-code"), "Tag"), " or ", l.T("code", l.Class("inline-code"), "Component"),
				". This means that, in addition to Nodes, ", l.T("code", l.Class("inline-code"), "Attribute"), " and ", l.T("code", l.Class("inline-code"), "EventBinding"),
				" are also Elements.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "page"},
			l.T("h2", "Page"),
			l.T("p", "A ", l.T("code", l.Class("inline-code"), "Page"), " is the root element in HLive. There will be a single page instance for a single connected user."),
			l.T("p", l.T("code", l.Class("inline-code"), "Page"), " has HTML5 boilerplate pre-defined. This boilerplate also includes HLive's JavaScript."),

			l.T("h3", l.Attrs{"id": "html-vs-websocket"}, "HTML vs WebSocket"),
			l.T("p", "When a user requests a page, there are two requests. The first is the initial request that generates the page's HTML. The second is to establish a WebSocket connection."),
			l.T("p",
				"HLive considers the initial HTML to be the Server Side Rendering phase (SSR). This SSR request will not be used when processing "+
					"WebSocket requests. This render is a good candidate for use in a CDN.",
			),
			l.T("p", "When an HLive SSR page is loaded in a browser, the HLive JavaScript library will kick into action."),
			l.T("p",
				"The first thing the JavaScript will do is establish a WebSocket connection to the server. This connection is made using the "+
					"same URL with ", l.T("code", l.Class("inline-code"), "?hlive=1"), " added to it. Due to typical load balancing strategies, the "+
					"server that HLive establishes a WebSocket connection to may not be the one that generated the SSR page.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pagesession"},
			l.T("h2", "PageSession"),
			l.T("p", "When the JavaScript establishes the WebSocket connection, the backend will create a new session and send down the session id to the browser."),
			l.T("p", "A ", l.T("code", l.Class("inline-code"), "PageSession"), " represents a single instance of a ", l.T("code", l.Class("inline-code"), "Page"), ". There will be a single WebSocket connection to a ", l.T("code", l.Class("inline-code"), "PageSession"), "."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pageserver"},
			l.T("h2", "PageServer"),
			l.T("p",
				"The ", l.T("code", l.Class("inline-code"), "PageServer"), " is what handles incoming HTTP requests. It's an ", l.T("code", l.Class("inline-code"), "http.Handler"),
				", so it can be used in your router of choice. When ", l.T("code", l.Class("inline-code"), "PageServer"), " receives a request, if the "+
					"request has the ", l.T("code", l.Class("inline-code"), "hlive=1"), " query parameter, it will start the WebSocket flow. It will "+
					"create a new instance of your ", l.T("code", l.Class("inline-code"), "Page"), ", then make a new ", l.T("code", l.Class("inline-code"), "PageSession"),
				". Finally, it will pass the request to ", l.T("code", l.Class("inline-code"), "Page"), "'s ", l.T("code", l.Class("inline-code"), "ServeWS"), " function.",
			),
			l.T("p", "If not, then it will create a new ", l.T("code", l.Class("inline-code"), "Page"), ", generate a complete SSR page render, return that, and discard that ", l.T("code", l.Class("inline-code"), "Page"), "."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "middleware"},
			l.T("h2", "Middleware"),
			l.T("p",
				"It's possible to wrap ", l.T("code", l.Class("inline-code"), "PageServer"), " in middleware. You can add data to the context as "+
					"normal. The context will be passed to your ", l.T("code", l.Class("inline-code"), "Component"), "'s ", l.T("code", l.Class("inline-code"), "Mount"),
				" function if it has one.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "pagesessionstore"},
			l.T("h2", "PageSessionStore"),
			l.T("p",
				"To manage all of its ", l.T("code", l.Class("inline-code"), "PageSession"), "s, ", l.T("code", l.Class("inline-code"), "PageServer"),
				" uses a ", l.T("code", l.Class("inline-code"), "PageSessionStore"), ". By default, each page gets its own ", l.T("code", l.Class("inline-code"), "PageSessionStore"),
				", but it's recommended that you have a single ", l.T("code", l.Class("inline-code"), "PageSessionStore"), " that's shared by all your ",
				l.T("code", l.Class("inline-code"), "Page"), "s on a server.",
			),
			l.T("p",
				l.T("code", l.Class("inline-code"), "PageSessionStore"), " can control the number of active ", l.T("code", l.Class("inline-code"), "PageSession"),
				"s you have at one time. This control can prevent your servers from becoming overloaded. Once the ", l.T("code", l.Class("inline-code"), "PageSession"),
				" limit is reached, ", l.T("code", l.Class("inline-code"), "PageSessionStore"), " will make incoming WebSocket requests wait for an "+
					"existing connection to disconnect.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "http-vs-websocket-render"},
			l.T("h2", "HTTP vs WebSocket Render"),
			l.T("p", l.T("code", l.Class("inline-code"), "Mount"), " is not called on SSR requests but is called on WebSocket requests."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "tree-and-tree-copy"},
			l.T("h2", "Tree and Tree Copy"),
			l.T("p", "Tree describes a Node and all its child Nodes."),
			l.T("p", "Tree copy is a critical process that takes your ", l.T("code", l.Class("inline-code"), "Page"), "'s Tree and makes a simplified clone of it. Once done, the only elements in the cloned Tree are ", l.T("code", l.Class("inline-code"), "Tag"), "s and ", l.T("code", l.Class("inline-code"), "Attribute"), "s."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "websocket-render-and-tree-diffing"},
			l.T("h2", "WebSocket Render and Tree Diffing"),
			l.T("p",
				"When it's time to do a WebSocket render, no HTML is rendered. ", l.T("sup", "(1)"), " What happens is a new Tree Copy is created "+
					"from the ", l.T("code", l.Class("inline-code"), "Page"), ". This Tree is compared to the Tree that should be in the browser. "+
					"The differences are calculated, and instructions are sent to the browser on updating its DOM with the new Tree.",
			),
			l.T("div", l.Class("note-box"),
				l.T("p", l.T("strong", "(1) "), "except Attributes, but that's just a convenient data format."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "first-websocket-render"},
			l.T("h2", "First WebSocket Render"),
			l.T("p",
				"When a WebSocket connection is successfully established, we need to do 2 ", l.T("code", l.Class("inline-code"), "Page"), " renders. "+
					"The first is to duplicate what should be in the browser. This render will create a Tree Copy as if it were going to be an SSR "+
					"render. This Tree is then set as the \"current\" Tree. Then a WebSocket Tree Copy is made. This copy will contain several "+
					"attributes not present in the HTML Tree. Also, each ", l.T("code", l.Class("inline-code"), "Component"), " in the Tree that "+
					"implements ", l.T("code", l.Class("inline-code"), "Mounter"), " will be called with the context, meaning the Tree may also have "+
					"more detail based on any data fetched. This render will then be diffed against the \"current\" Tree, and the diff instructions "+
					"sent to the browser like normal.",
			),
			l.T("p", "For an initial, successful ", l.T("code", l.Class("inline-code"), "Page"), " load, there will be 3 renders: 2 HTML renders and a WebSocket render."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "autorender-and-manual-render"},
			l.T("h2", "AutoRender and Manual Render"),
			l.T("p", "By default, HLive's ", l.T("code", l.Class("inline-code"), "Component"), " will do a render every time an ", l.T("code", l.Class("inline-code"), "EventBinding"), " is triggered."),
			l.T("p", "This behaviour can be turned off on a ", l.T("code", l.Class("inline-code"), "Component"), " by setting ", l.T("code", l.Class("inline-code"), "AutoRender"), " to ", l.T("code", l.Class("inline-code"), "false"), "."),
			l.T("p",
				"If you set ", l.T("code", l.Class("inline-code"), "AutoRender"), " to ", l.T("code", l.Class("inline-code"), "false"), " you can manually "+
					"trigger a WebSocket render by calling ", l.T("code", l.Class("inline-code"), "hlive.Render(ctx context.Context)"), " with the "+
					"context passed to your handler.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "local-render-concept"},
			l.T("h2", "Local Render"),
			l.T("p",
				"If you want to render only a single ", l.T("code", l.Class("inline-code"), "Component"), " and not the whole page, you can call ",
				l.T("code", l.Class("inline-code"), "hlive.RenderComponent(ctx context.Context, comp Componenter)"), ". You will also want to set any "+
					"relevant ", l.T("code", l.Class("inline-code"), "Component"), "s to ", l.T("code", l.Class("inline-code"), "AutoRender"), " ",
				l.T("code", l.Class("inline-code"), "false"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "differ"},
			l.T("h2", "Differ"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "Differ"), " is HLive's tree-diffing engine. Its entry point, ",
				l.T("code", l.Class("inline-code"), "Trees(selector, path string, oldNode, newNode any) ([]Diff, error)"),
				", walks an \"old\" tree (what the browser currently has) and a \"new\" tree (the latest render) in lockstep and "+
					"returns a flat list of ", l.T("code", l.Class("inline-code"), "Diff"), " values describing how to turn one into the other.",
			),
			l.T("p",
				"Each ", l.T("code", l.Class("inline-code"), "Diff"), " has a ", l.T("code", l.Class("inline-code"), "Root"),
				" (", l.T("code", l.Class("inline-code"), `"doc"`), " for the whole page, or a component's element ID for a scoped diff), a ",
				l.T("code", l.Class("inline-code"), "Path"), " of child indexes locating the node under that root, a ",
				l.T("code", l.Class("inline-code"), "Type"), " (", l.T("code", l.Class("inline-code"), "DiffCreate"), ", ",
				l.T("code", l.Class("inline-code"), "DiffUpdate"), ", or ", l.T("code", l.Class("inline-code"), "DiffDelete"), "), "+
					"and a payload describing what changed: a ", l.T("code", l.Class("inline-code"), "Tag"), ", ", l.T("code", l.Class("inline-code"), "Text"),
				", ", l.T("code", l.Class("inline-code"), "Attribute"), ", or ", l.T("code", l.Class("inline-code"), "HTML"), " value.",
			),
			l.T("p",
				"Where both sides have the same kind of node, the comparison goes type-specific: strings and ", l.T("code", l.Class("inline-code"), "HTML"),
				" values are compared directly, tags are diffed attribute-by-attribute and then recursed into child-by-child, and a tag carrying an "+
					"ID attribute resets the diff's root to that component so its descendants are addressed relative to the component, not the page. "+
					"This is what lets a component's subtree be patched independently of the rest of the page.",
			),
			l.T("p",
				"The resulting ", l.T("code", l.Class("inline-code"), "[]Diff"), " is serialized to a wire message and sent down the WebSocket, "+
					"where HLive's client-side JavaScript applies each instruction directly to the real DOM.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "render-concept"},
			l.T("h2", "Render"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "Renderer"), " is the piece that turns a tree of Nodes into HTML bytes. Its ",
				l.T("code", l.Class("inline-code"), "HTML(w io.Writer, el any) error"), " method writes the opening tag, renders each "+
					"Attribute (HTML-escaping values by default), recurses into the tag's children unless it's Void, and writes the closing "+
					"tag. It has no diffing logic of its own — it only knows how to serialize whatever Node tree it's handed.",
			),
			l.T("p",
				"The walk that builds that tree lives one layer up, in a ", l.T("code", l.Class("inline-code"), "Pipeline"), " of ",
				l.T("code", l.Class("inline-code"), "PipelineProcessor"), " stages. ", l.T("code", l.Class("inline-code"), "Page"),
				" keeps two pipelines: an SSR pipeline that ends by calling ", l.T("code", l.Class("inline-code"), "Renderer"),
				" to produce the HTML response for a plain HTTP request, and a diff pipeline that produces an in-memory tree (no HTML "+
					"writing at all) for the ", l.T("code", l.Class("inline-code"), "Differ"), " to compare against what the browser already has.",
			),
			l.T("p",
				"The package-level ", l.T("code", l.Class("inline-code"), "Render(ctx)"), " and ", l.T("code", l.Class("inline-code"), "RenderComponent(ctx, comp)"),
				" functions are thin wrappers: they pull a render function out of the context and call it. ", l.T("code", l.Class("inline-code"), "Page"),
				" installs those functions when a WebSocket connection is established, so calling either from inside an event handler runs the "+
					"diff pipeline, diffs the result, and pushes the resulting Diffs down the WebSocket — for the whole page, or scoped to a "+
					"single component.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "html-type"},
			l.T("h2", "HTML Type"),
			l.T("p",
				"HLive's ", l.T("code", l.Class("inline-code"), "HTML"), " type is a special ", l.T("code", l.Class("inline-code"), "string"),
				" type that will render what you've set, unescaped. One rule is that the HTML in ", l.T("code", l.Class("inline-code"), "HTML"),
				" must have a single root node.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "javascript"},
			l.T("h2", "JavaScript"),
			l.T("p", "The goal of HLive is to not require the developer to write any JavaScript. As such, we have unique solutions for things like giving fields focus."),
			l.T("p",
				"Nothing is preventing you from adding your own JavaScript. If JavaScript changes the DOM in the browser, you could cause HLive's "+
					"diffing to stop working. This is also ", l.T("a", l.Attrs{
					"href":   "https://reactjs.org/docs/integrating-with-other-libraries.html#integrating-with-dom-manipulation-plugins",
					"target": "_blank", "rel": "noopener noreferrer",
				}, "true in libraries like ReactJS"), ".",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "virtual-dom-browser-dom"},
			l.T("h2", "Virtual DOM, Browser DOM"),
			l.T("p", "HLive is blind to the actual state of the browser's DOM. It assumes that it's what it has set it to."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "lifecycle"},
			l.T("h2", "Lifecycle"),
			l.T("p",
				"A ", l.T("code", l.Class("inline-code"), "Component"), " can opt into two small interfaces: ", l.T("code", l.Class("inline-code"), "Mounter"),
				", with ", l.T("code", l.Class("inline-code"), "Mount(ctx context.Context)"), ", and ", l.T("code", l.Class("inline-code"), "Unmounter"),
				", with ", l.T("code", l.Class("inline-code"), "Unmount(ctx context.Context)"), ". A ", l.T("code", l.Class("inline-code"), "ComponentMountable"),
				" (created with ", l.T("code", l.Class("inline-code"), "l.CM"), ") gives you both, wired up through ", l.T("code", l.Class("inline-code"), "SetMount"),
				" and ", l.T("code", l.Class("inline-code"), "SetUnmount"), ".",
			),
			l.T("p",
				"These hooks are only triggered by the diff pipeline, never by the plain SSR pipeline. The first time a component is seen in "+
					"that pipeline it's assigned its permanent element ID, and ", l.T("code", l.Class("inline-code"), "Mount"), " fires at that "+
					"same moment — once per component, no matter how many renders follow.",
			),
			l.T("p",
				"This is why a fresh page load does three renders in total, as described under ", l.T("a", l.Attrs{"href": "#first-websocket-render"}, "First WebSocket Render"),
				": the initial HTTP response is one SSR render with no ", l.T("code", l.Class("inline-code"), "Mount"), " calls. When the "+
					"WebSocket then connects, ", l.T("code", l.Class("inline-code"), "Page"), " does a second SSR render (discarding the HTML) "+
					"just to record a baseline of what the browser already has, then a diff-pipeline render — the third render — where every "+
					"component's ", l.T("code", l.Class("inline-code"), "Mount"), " actually fires for the first time.",
			),
			l.T("p",
				l.T("code", l.Class("inline-code"), "Unmount"), " is called later, when the ", l.T("code", l.Class("inline-code"), "Page"),
				" closes (for example when the user disconnects), for every component that implements ", l.T("code", l.Class("inline-code"), "Unmounter"),
				". ", l.T("code", l.Class("inline-code"), "Page"), " also exposes separate, page-level ", l.T("code", l.Class("inline-code"), "HookMountAdd"),
				"/", l.T("code", l.Class("inline-code"), "HookUnmountAdd"), "/", l.T("code", l.Class("inline-code"), "HookBeforeMountAdd"),
				" hooks that run around the WebSocket connect/disconnect itself — useful for page-wide setup and teardown that isn't tied "+
					"to any single component's mount state.",
			),
		),

		l.T("div", l.Class("pagination"),
			l.T("a", l.Attrs{"href": "/examples"}, "← Examples"),
			l.T("a", l.Attrs{"href": "/known-issues"}, "Known Issues →"),
		),
	)

	return page
}
