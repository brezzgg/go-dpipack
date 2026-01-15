package config

import (
	"bufio"
	"regexp"
	"strings"

	"github.com/brezzgg/go-packages/lg"
)

var (
	reRe  = regexp.MustCompile(`^region\s*\(([a-zA-Z0-9_-]{2,128})\):\s*$`)
	ereRe = regexp.MustCompile(`^endregion\s*\(\);\s*$`)
	letRe = regexp.MustCompile(`^let\s+([a-zA-Z0-9_-]{2,128})\s*\((.+)\)\s*$`)
	envRe = regexp.MustCompile(`%[A-Za-z0-9_-]+%`)
)

func (c *Config) Parse(s *bufio.Scanner) error {
	if c.Vars == nil {
		c.Vars = make(Vars)
	}

	var (
		region = ""
		lines  []string
	)

	for s.Scan() {
		line := s.Text()
		trim := strings.TrimSpace(line)
		if trim == "" && strings.HasPrefix(trim, "#") {
			continue
		}

		if match := letRe.FindStringSubmatch(line); len(match) > 2 {
			c.Vars[match[1]] = match[2]
			continue
		}

		if ereRe.MatchString(line) {
			c.writeRegion(region, lines)
			region = ""
			lines = lines[:0]
			continue
		}

		if match := reRe.FindStringSubmatch(line); len(match) > 1 {
			if ok := c.writeRegion(region, lines); ok {
				region = match[1]
				lines = lines[:0]
			} else {
				region = match[1]
			}
			continue
		}

		if region != "" {
			lines = append(lines, line)
		}
	}

	c.writeRegion(region, lines)

	if s.Err() != nil {
		return lg.Ef("failed to scan line: %s", s.Err().Error())
	}

	return nil
}

func (c *Config) writeRegion(region string, lines []string) bool {
	if region != "" && len(lines) > 0 {
		linesCopy := make([]string, len(lines))
		copy(linesCopy, lines)

		c.Regions = append(c.Regions, Region{
			Name:  region,
			Lines: linesCopy,
		})
		return true
	}
	return false
}

func (c *Config) GetRequiredVars() []string {
	index := make(map[string]bool, len(c.Regions))
	for _, r := range c.Regions {
		if vars, ok := r.GetRequiredVars(); ok {
			for _, v := range vars {
				if _, ok := index[v]; ok {
					continue
				}
				index[v] = true
			}
		}
	}
	var res []string
	for k := range index {
		res = append(res, k)
	}
	return res
}
