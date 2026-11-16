package entity

import "strings"

type Catalog struct {
	Languages []Language
}

func (c Catalog) FindLanguage(id string) (Language, bool) {
	for _, language := range c.Languages {
		if strings.EqualFold(language.Id, id) {
			return language, true
		}
	}
	return Language{}, false
}
