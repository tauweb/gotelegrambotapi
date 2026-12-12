package schema

import (
	"regexp"
	"strings"
)

var returnPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)On success, ((?:Array of )?(?:[A-Za-z][A-Za-z0-9]*)) (?:is|are) returned[.]`),
	regexp.MustCompile(`(?i)\bReturns information about the bot in the form of a ([A-Z][A-Za-z0-9]*) object[.]`),
	regexp.MustCompile(`(?i)\bReturns ((?:Array of )?True)[.]`),
	regexp.MustCompile(`(?i)\bReturns (True) on success[.]`),
}

var documentedTypeReturns = []*regexp.Regexp{
	regexp.MustCompile(`\bReturns (?:an? )?((?:Array of )?@[A-Z][A-Za-z0-9]*@)(?: objects?)?(?: on success)?[.]`),
	regexp.MustCompile(`\bReturns (?:the [^.;]+ )?((?:Array of )?@[A-Z][A-Za-z0-9]*@)(?: object)? on success[.]`),
	regexp.MustCompile(`\bReturns [^.;]+ as an? (@[A-Z][A-Za-z0-9]*@) object[.]`),
	regexp.MustCompile(`\bReturns the (@[A-Z][A-Za-z0-9]*@) of the [^.;]+ on success[.]`),
	regexp.MustCompile(`\bOn success, returns an? (@[A-Z][A-Za-z0-9]*@) object[.]`),
	regexp.MustCompile(`\bOn success, (?:the |an? |the [^.;]+ )?((?:Array of )?@[A-Z][A-Za-z0-9]*@)(?: objects?)?(?: of the [^.;]+)? (?:is|are) returned[.]`),
	regexp.MustCompile(`\bReturns (?:the [^.;]+ as )?(Integer|String|Boolean|Float) on success[.]`),
}

var conditionalReturn = regexp.MustCompile(`\bOn success, if [^.;]+ (@[A-Z][A-Za-z0-9]*@) is returned; otherwise, (True) is returned[.]`)

func noParameters(text string) bool {
	text = strings.ToLower(text)
	return strings.Contains(text, "requires no parameters") || strings.Contains(text, "no parameters required")
}

func documentedReturn(lines []string) string {
	var result string
	for _, line := range lines {
		if tableCells(line) != nil {
			break
		}
		marked := strings.ReplaceAll(typeLink.ReplaceAllString(line, "@$1@"), "*", "")
		if match := conditionalReturn.FindStringSubmatch(marked); len(match) == 3 {
			return strings.Trim(match[1], "@") + " or " + match[2]
		}
		for _, pattern := range documentedTypeReturns {
			if match := pattern.FindStringSubmatch(marked); len(match) == 2 {
				candidate := strings.ReplaceAll(match[1], "@", "")
				if result != "" && result != candidate {
					return ""
				}
				result = candidate
			}
		}
		plain := strings.ReplaceAll(marked, "@", "")
		for _, pattern := range returnPatterns {
			match := pattern.FindStringSubmatch(plain)
			if len(match) == 2 {
				if result != "" && result != match[1] {
					return ""
				}
				result = match[1]
			}
		}
	}
	return result
}
