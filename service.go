package markdownToHtml

import (
	"strings"
)

type htmlList struct {
	html  html
	index int
}

type html struct {
	markDown string
	start    string
	end      string
}

func searchHeader(line string) (bool, html) {
	switch {
	case strings.HasPrefix(line, "# "):
		return true, html{
			markDown: "# ",
			start:    "<h1>",
			end:      "</h1>",
		}
	case strings.HasPrefix(line, "## "):
		return true, html{
			markDown: "## ",
			start:    "<h2>",
			end:      "</h2>",
		}
	}
	return false, html{}
}

func searchList(line string) (bool, html, int) {
	trimLine := strings.TrimLeft(line, " ")
	switch {
	case strings.HasPrefix(trimLine, "* "):
		return true, html{
			markDown: "* ",
			start:    "<ul>",
			end:      "</ul>",
		}, strings.Index(line, "* ")
	}
	return false, html{}, 0
}

func Transform(markdown string) string {
	lines := strings.Split(markdown, "\n")
	result := ""

	var appliedLists []htmlList
	startedParagraph := false
	for _, line := range lines {
		// search for list
		ok, element, index := searchList(line)
		if ok {
			htmlL := strings.TrimLeft(line, " ")
			htmlL = strings.Replace(htmlL, element.markDown, "", 1)

			if appliedLists == nil {
				// start a new list
				result += element.start + "\n"
				appliedLists = append(appliedLists, htmlList{
					html:  element,
					index: index,
				})

				// append the list item
				result += "<li>" + htmlL + "</li>" + "\n"
			} else {
				// I have a list started
				lastList := appliedLists[len(appliedLists)-1]
				switch {
				case lastList.index == index:
					// append the list item
					result += "<li>" + htmlL + "</li>" + "\n"
				case lastList.index < index:
					result += element.start + "\n"
					appliedLists = append(appliedLists, htmlList{
						html:  element,
						index: index,
					})
					// append the list item
					result += "<li>" + htmlL + "</li>" + "\n"
				case lastList.index > index:
					// End lists and remove them from the applied list
					var remainingList []htmlList
					for i := len(appliedLists) - 1; i >= 0; i-- {
						if appliedLists[i].index > index {
							result += appliedLists[i].html.end + "\n"
						} else {
							remainingList = append([]htmlList{appliedLists[i]}, remainingList...)
						}
					}
					appliedLists = remainingList
					result += "<li>" + htmlL + "</li>" + "\n"
				}
			}

			continue
		} else if appliedLists != nil {
			htmlL := strings.TrimLeft(line, " ")
			htmlL = strings.Replace(htmlL, element.markDown, "", 1)
			// End lists and remove them from the applied list
			var remainingList []htmlList
			for i := len(appliedLists) - 1; i >= 0; i-- {
				if appliedLists[i].index > index {
					result += appliedLists[i].html.end + "\n"
				} else {
					remainingList = append([]htmlList{appliedLists[i]}, remainingList...)
				}
			}
			appliedLists = remainingList
			result += "<li>" + htmlL + "</li>" + "\n"
		}

		// Search for heading
		ok, element = searchHeader(line)
		if ok {
			htmlL := element.start + strings.Replace(line, element.markDown, "", 1) + element.end
			result = result + htmlL + "\n"

			continue
		}

		// Checking if a paragraph was started
		if line == "" {
			if startedParagraph {
				result += "</p>\n"
				startedParagraph = false
			}
			continue
		}

		if !startedParagraph {
			result += "<p>" + line
			startedParagraph = true
		} else {
			result += "\n" + line
		}
	}

	if startedParagraph {
		result += "</p>"
	}

	for index := len(appliedLists) - 1; index >= 0; index-- {
		result += appliedLists[index].html.end + "\n"
	}

	return result
}
