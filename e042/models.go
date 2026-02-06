package e042

import (
	"erptoturnkey-4.1/common"
)

/* E0402 -----------------------------------------------*/
type BranchTrackBlank struct {
	Head    string  `xml:"xmlns:xsi,attr"`
	Head1   string  `xml:"xmlns,attr"`
	Head2   string  `xml:"xsi:schemaLocation,attr"`
	Main    Main    `xml:"Main"`
	Details Details `xml:"Details"`
}

// Main is generated from an XSD element
type Main struct {
	HeadBan      common.BAN             `xml:"HeadBan"`
	BranchBan    common.BAN             `xml:" BranchBan"`
	InvoiceType  common.InvoiceTypeEnum `xml:"InvoiceType"`
	YearMonth    string                 `xml:"YearMonth"`
	InvoiceTrack string                 `xml:"InvoiceTrack"`
}

func (c Main) Checked() string {
	errmsg := ""
	errmsg += c.HeadBan.Checked()
	errmsg += c.HeadBan.Checked()
	errmsg += c.InvoiceType.Checked()
	errmsg += common.InvoiceMonth(c.YearMonth)
	errmsg += common.InvoiceTrack(c.InvoiceTrack)
	return errmsg
}

// Details is generated from an XSD element
type Details struct {
	BranchTrackBlankItem []BranchTrackBlankItem `xml:" BranchTrackBlankItem"`
}

func (c Details) Checked() string {
	errmsg := ""
	for _, tmp := range c.BranchTrackBlankItem {
		errmsg += tmp.Checked()
	}
	return errmsg
}

// BranchTrackBlankItem is generated from an XSD element
type BranchTrackBlankItem struct {
	InvoiceBeginNo string `xml:"InvoiceBeginNo"`
	InvoiceEndNo   string `xml:"InvoiceEndNo"`
}

func (c BranchTrackBlankItem) Checked() string {
	errmsg := ""
	errmsg += common.InvoiceNo(c.InvoiceBeginNo)
	errmsg += common.InvoiceNo(c.InvoiceEndNo)
	return errmsg
}
