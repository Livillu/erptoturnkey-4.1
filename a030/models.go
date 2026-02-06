package a030

import (
	"erptoturnkey-4.1/common"
)

/* A0301 -----------------------------------------------*/
type RejectInvoice struct {
	Head                string                   `xml:"xmlns:xsi,attr"`
	Head1               string                   `xml:"xmlns,attr"`
	Head2               string                   `xml:"xsi:schemaLocation,attr"`
	RejectInvoiceNumber common.InvoiceNumberType `xml:"RejectInvoiceNumber"`
	InvoiceDate         common.DateType          `xml:"InvoiceDate"`
	BuyerID             common.BAN               `xml:"BuyerId"`
	SellerID            common.BAN               `xml:"SellerId"`
	RejectDate          common.DateType          `xml:"RejectDate"`
	RejectTime          common.TimeType          `xml:"RejectTime"`
	RejectReason        string                   `xml:"RejectReason"`
}

func (c RejectInvoice) Checked() string {
	errmsg := ""
	errmsg += c.RejectInvoiceNumber.Checked()
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.RejectDate.Checked()
	errmsg += c.RejectTime.Checked()
	counts := len([]rune(c.RejectReason))
	if counts < 1 || counts > 20 {
		errmsg += "發票退回原因欄位錯誤,長度不為空需小於等於20!!!\t"
	}
	return errmsg
}

/* A0302 A0601-----------------------------------------------*/
type RejectInvoiceConfirm struct {
	Head                string                   `xml:"xmlns:xsi,attr"`
	Head1               string                   `xml:"xmlns,attr"`
	Head2               string                   `xml:"xsi:schemaLocation,attr"`
	RejectInvoiceNumber common.InvoiceNumberType `xml:"RejectInvoiceNumber"`
	InvoiceDate         common.DateType          `xml:"InvoiceDate"`
	BuyerID             common.BAN               `xml:"BuyerId"`
	SellerID            common.BAN               `xml:"SellerId"`
	RejectDate          common.DateType          `xml:"RejectDate"`
	RejectTime          common.TimeType          `xml:"RejectTime"`
}

func (c RejectInvoiceConfirm) Checked() string {
	errmsg := ""
	errmsg += c.RejectInvoiceNumber.Checked()
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.RejectDate.Checked()
	errmsg += c.RejectTime.Checked()
	return errmsg
}
