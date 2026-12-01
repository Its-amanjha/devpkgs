package app

import "devpkgs/internal/pm"

// Registry metadata is remote JSON rendered straight into the terminal, so it
// is filtered on ingest as well as at the render boundary. Package names come
// from the local machine but are shown in the same panels, so they are treated
// as untrusted too.

func sanitizeNpmDetails(in map[string]*pm.NpmDetailData) map[string]*pm.NpmDetailData {
	for key, d := range in {
		if d == nil {
			continue
		}
		d.Name = SanitizeLine(d.Name)
		d.Version = SanitizeLine(d.Version)
		d.Description = SanitizeText(d.Description)
		d.License = SanitizeLine(d.License)
		d.Homepage = SanitizeLine(d.Homepage)
		in[key] = d
	}
	return in
}

func sanitizePipDetails(in map[string]*pm.PipDetailData) map[string]*pm.PipDetailData {
	for key, d := range in {
		if d == nil {
			continue
		}
		d.Name = SanitizeLine(d.Name)
		d.Version = SanitizeLine(d.Version)
		d.Summary = SanitizeText(d.Summary)
		d.License = SanitizeLine(d.License)
		d.HomePage = SanitizeLine(d.HomePage)
		d.Author = SanitizeLine(d.Author)
		in[key] = d
	}
	return in
}

func sanitizeWingetDetail(d *pm.WingetDetailData) *pm.WingetDetailData {
	if d == nil {
		return nil
	}
	d.Version = SanitizeLine(d.Version)
	d.Publisher = SanitizeLine(d.Publisher)
	d.Homepage = SanitizeLine(d.Homepage)
	d.License = SanitizeLine(d.License)
	d.Description = SanitizeText(d.Description)
	return d
}

func sanitizeSearchResults(in []pm.SearchResult) []pm.SearchResult {
	for i := range in {
		in[i].Name = SanitizeLine(in[i].Name)
		in[i].Description = SanitizeText(in[i].Description)
		in[i].Version = SanitizeLine(in[i].Version)
	}
	return in
}

func sanitizeFormulae(in map[string]pm.FormulaData) map[string]pm.FormulaData {
	for key, f := range in {
		f.Desc = SanitizeText(f.Desc)
		f.Homepage = SanitizeLine(f.Homepage)
		f.License = SanitizeLine(f.License)
		for i := range f.Dependencies {
			f.Dependencies[i] = SanitizeLine(f.Dependencies[i])
		}
		for i := range f.BuildDependencies {
			f.BuildDependencies[i] = SanitizeLine(f.BuildDependencies[i])
		}
		in[key] = f
	}
	return in
}
