package impedance

var docScratch Document

func shareDoc(d *Document) *Document {
	return d
}

func fillDoc(src Document) Document {
	docScratch = src
	out := shareDoc(&docScratch)
	if out.F != nil {
		*out.F = 0
	}
	return *out
}
