package schema

import (
	"regexp"

	"gopkg.in/yaml.v3"
)

// The rules Decap and Pages CMS keep in their configs, read into the same Field rules as omasiv.yml (ADR 0081). A rule
// the source tool does not apply to the field's type is dropped with a warning, and so is a pattern this app's engine
// cannot compile, since the source tool accepted it and the rule cannot be enforced here.

// toolPattern returns the pattern if it compiles here, and warns and returns false if it does not.
func toolPattern(regex, where, name string, w *walk) (string, bool) {
	if _, err := regexp.Compile(regex); err != nil {
		w.warnf("%s: field %q: pattern %q cannot be checked here, so it is not enforced (%v)", where, name, regex, err)
		return "", false
	}
	return regex, true
}

// decapRules reads a Decap field's rules: pattern as [regex, message], min and max on a number or a list widget.
func decapRules(n *yaml.Node, f *Field, widget, where string, w *walk) error {
	if get(n, "pattern") != nil {
		items, err := seq(n, "pattern")
		if err != nil {
			return err
		}
		if len(items) == 0 || len(items) > 2 || items[0].Kind != yaml.ScalarNode {
			return at(get(n, "pattern"), "pattern is a regular expression and, optionally, a message")
		}
		if f.Type != String && f.Type != Text {
			w.warnf("%s: field %q: Decap does not apply a pattern to %s fields; it is not enforced", where, f.Name, f.Type)
		} else if re, ok := toolPattern(items[0].Value, where, f.Name, w); ok {
			f.Pattern, f.Partial = re, true
			if len(items) == 2 {
				f.Message = items[1].Value
			}
		}
	}
	lo, err := number(n, "min")
	if err != nil {
		return err
	}
	hi, err := number(n, "max")
	if err != nil {
		return err
	}
	switch {
	case f.Type == Number && widget == "number":
		f.Min, f.Max = lo, hi
	case f.Type == List && widget == "list":
		// Decap applies a list's bounds only when both are set.
		if (lo == nil) != (hi == nil) {
			w.warnf("%s: field %q: Decap applies a list's min and max only together; neither is enforced", where, f.Name)
		} else {
			f.Min, f.Max = lo, hi
		}
	case lo != nil || hi != nil:
		w.warnf("%s: field %q: Decap does not apply min and max to this widget; they are not enforced", where, f.Name)
	}
	return nil
}

// pagesRules reads a Pages CMS field's rules: pattern (a regex, or a regex and a message), minlength and maxlength on a
// string or text, min and max under options on a number, and list: {min, max}. The list bounds count items.
func pagesRules(n *yaml.Node, f *Field, options *yaml.Node, where string, w *walk) error {
	var err error
	if p := get(n, "pattern"); p != nil {
		var regex, message string
		switch {
		case p.Kind == yaml.ScalarNode:
			regex = p.Value
		case isMap(p):
			if regex, err = str(p, "regex"); err != nil {
				return err
			}
			if message, err = str(p, "message"); err != nil {
				return err
			}
		default:
			return at(p, "pattern is a regular expression, or a regex and a message")
		}
		if f.Type != String && f.Type != Text {
			w.warnf("%s: field %q: Pages CMS applies a pattern to strings and text; it is not enforced here", where, f.Name)
		} else if re, ok := toolPattern(regex, where, f.Name, w); ok {
			f.Pattern, f.Message, f.Partial = re, message, true
		}
	}
	switch f.Type {
	case String, Text:
		if f.Min, err = number(options, "minlength"); err != nil {
			return err
		}
		if f.Max, err = number(options, "maxlength"); err != nil {
			return err
		}
	case Number:
		if f.Min, err = number(options, "min"); err != nil {
			return err
		}
		if f.Max, err = number(options, "max"); err != nil {
			return err
		}
	case List:
		if get(options, "minlength") != nil || get(options, "maxlength") != nil {
			w.warnf("%s: field %q: minlength and maxlength apply to the items of a list, which are not checked; not enforced", where, f.Name)
		}
	}
	// list: {min, max} counts the items, and replaces any bounds the items would have had.
	if l := get(n, "list"); isMap(l) {
		lo, err := number(l, "min")
		if err != nil {
			return err
		}
		hi, err := number(l, "max")
		if err != nil {
			return err
		}
		if lo != nil || hi != nil {
			f.Min, f.Max = lo, hi
		}
	}
	return nil
}
