package e041

import (
	"erptoturnkey-4.1/common"
)

/* E0401 -----------------------------------------------*/
type BranchTrack struct {
	Head    string  `xml:"xmlns:xsi,attr"`
	Head1   string  `xml:"xmlns,attr"`
	Head2   string  `xml:"xsi:schemaLocation,attr"`
	Main    Main    `xml:"Main"`
	Details Details `xml:"Details"`
}

// Main is generated from an XSD element
type Main struct {
	HeadBan        common.BAN             `xml:"HeadBan"`
	BranchBan      common.BAN             `xml:"BranchBan"`
	InvoiceType    common.InvoiceTypeEnum `xml:"InvoiceType"`
	YearMonth      string                 `xml:"YearMonth"`
	InvoiceTrack   string                 `xml:"InvoiceTrack"`
	InvoiceBeginNo string                 `xml:"InvoiceBeginNo"`
	InvoiceEndNo   string                 `xml:"InvoiceEndNo"`
}

func (c Main) Checked() string {
	errmsg := ""
	errmsg += c.HeadBan.Checked()
	errmsg += c.HeadBan.Checked()
	errmsg += c.InvoiceType.Checked()
	errmsg += common.InvoiceMonth(c.YearMonth)
	errmsg += common.InvoiceTrack(c.InvoiceTrack)
	errmsg += common.InvoiceNo(c.InvoiceBeginNo)
	errmsg += common.InvoiceNo(c.InvoiceEndNo)
	return errmsg
}

type Details struct {
	BranchTrackItem []BranchTrackItem `xml:"BranchTrackItem"`
}

func (c Details) Checked() string {
	errmsg := ""
	for _, tmp := range c.BranchTrackItem {
		errmsg += tmp.Checked()
	}
	return errmsg
}

// BranchTrackItem is generated from an XSD element
type BranchTrackItem struct {
	InvoiceBeginNo string `xml:" InvoiceBeginNo"`
	InvoiceEndNo   string `xml:"InvoiceEndNo"`
	InvoiceBooklet int    `xml:"InvoiceBooklet"`
}

func (c BranchTrackItem) Checked() string {
	errmsg := ""
	errmsg += common.InvoiceBooks(c.InvoiceBooklet)
	errmsg += common.InvoiceNo(c.InvoiceBeginNo)
	errmsg += common.InvoiceNo(c.InvoiceEndNo)
	return errmsg
}
