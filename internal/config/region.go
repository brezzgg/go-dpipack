package config

import (
	"strings"

	"github.com/brezzgg/go-packages/lg"
)

func (r *Region) Compile(vars Vars) (string, error) {
	var builder strings.Builder
	for _, l := range r.Lines {
		l = strings.TrimRight(l, " ")
		builder.WriteString(l)
		builder.WriteString(" ")
	}
	str := builder.String()

	notFound := make(map[string]struct{})
	str = envRe.ReplaceAllStringFunc(str, func(s string) string {
		name := r.parseVar(s)

		if val, ok := vars[name]; ok {
			return val
		}

		if _, ok := notFound[name]; !ok {
			notFound[name] = struct{}{}
		}
		return str
	})

	if len(notFound) > 0 {
		missing := make([]string, 0, len(notFound))
		for k := range notFound {
			missing = append(missing, k)
		}
		return "", lg.Ef("region %s: value(s) not found for variable(s) '%s'", r.Name, strings.Join(missing, ","))
	}

	return str, nil
}

func (r *Region) GetRequiredVars() ([]string, bool) {
	str := ""
	for _, l := range r.Lines {
		str = str + l
	}

	if found := envRe.FindAllString(str, -1); found != nil {
		index := make(map[string]bool)
		for _, val := range found {
			if _, ok := index[val]; ok {
				continue
			}
			index[val] = true
		}
		var res []string
		for k := range index {
			res = append(res, r.parseVar(k))
		}
		return res, true
	}

	return nil, false
}

func (r *Region) parseVar(str string) string {
	return str[1 : len(str)-1]
}
