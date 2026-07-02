package page

import l "github.com/SamHennessy/hlive"

func HLiveKitComponentList() *l.Page {
	return hkPage("Component List", "Component List", "/hlivekit/component-list",
		hkPageHeader("Component List", "Manage a dynamic collection of components, like the rows of a table, without leaking memory."),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("h2", "Overview"),
			l.T("p",
				l.T("code", l.Class("inline-code"), "hlivekit.ComponentList"), " holds a growing and shrinking set of child components — "+
					"search results, table rows, chat messages, anything added and removed at runtime. The problem it solves is cleanup: every "+
					"item you add is required to be an ", l.T("code", l.Class("inline-code"), "l.Teardowner"), " (what you get back from ",
				l.T("code", l.Class("inline-code"), "l.CM"), "), and the list calls ", l.T("code", l.Class("inline-code"), "Teardown"),
				" on an item the moment it's removed. Skip the list and manage a plain slice yourself, and it's easy to leave event bindings "+
					"and mount state behind every time a row disappears.",
			),
			l.T("p",
				"For lists whose items don't need any cleanup — static rows you never remove, say — there's a lighter-weight ",
				l.T("code", l.Class("inline-code"), "hlivekit.ComponentListSimple"), ", which skips the teardown bookkeeping entirely.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "api"},
			l.T("h2", "API"),
			l.T("ul",
				l.T("li", l.T("code", l.Class("inline-code"), "hlivekit.NewComponentList(name string, elements ...any) *ComponentList"), " — create a list. (Shortcut: ", l.T("code", l.Class("inline-code"), "hlivekit.List"), ".)"),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentList).AddItem(items ...l.Teardowner)"), " — add one or more items to the list."),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentList).RemoveItems(items ...l.Teardowner)"), " — remove specific items and call ", l.T("code", l.Class("inline-code"), "Teardown"), " on each."),
				l.T("li", l.T("code", l.Class("inline-code"), "(*ComponentList).RemoveAllItems()"), " — clear the list, tearing down every item."),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "use-case"},
			l.T("h2", "Use case"),
			l.T("p",
				"A to-do list where each task is its own component with its own edit/delete buttons and event bindings. Tasks come and go as "+
					"the user adds and deletes them, so each one needs to be an ", l.T("code", l.Class("inline-code"), "l.CM"), " component ("+
					"a ", l.T("code", l.Class("inline-code"), "Teardowner"), "), and ", l.T("code", l.Class("inline-code"), "ComponentList"),
				" makes sure deleting a task also cleans up everything that task registered.",
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "code-sample"},
			l.T("h2", "Code sample"),
			l.T("p", "Adapted from the ", l.T("a", l.Attrs{"href": "/examples/to-do-list"}, "To Do List example"), ":"),
			highlightBlock("go", `taskList := hlivekit.NewComponentList("div")

func addTask(label string) {
	// A ComponentMountable satisfies Teardowner, so the list can clean it up later.
	task := l.NewComponentMountable("div")

	task.Add(
		Span(label), " ",
		Button("Delete", l.On("click", func(_ context.Context, _ l.Event) {
			// Removes the item and calls its Teardown, releasing its
			// event bindings and mount state.
			taskList.RemoveItems(task)
		})),
	)

	taskList.AddItem(task)
}`),
		),
	)
}
