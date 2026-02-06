package e050

import (
	"erptoturnkey-4.1/common"
)

/* E0501 -----------------------------------------------*/
type InvoiceAssignNo struct {
	Ban            common.BAN             `xml:"Ban"`
	InvoiceType    common.InvoiceTypeEnum `xml:"InvoiceType"`
	YearMonth      string                 `xml:"YearMonth"`
	InvoiceTrack   string                 `xml:"InvoiceTrack"`
	InvoiceBeginNo string                 `xml:" InvoiceBeginNo"`
	InvoiceEndNo   string                 `xml:"InvoiceEndNo"`
	InvoiceBooklet int                    `xml:"InvoiceBooklet"`
}

/* E0502 營業人進項存證發票檔訊息-----------------------------------------------*/
type InputInvoice struct {
	Main            	 Main            `xml:"Main"`
}
type InputInvoice_Cancel struct {
	Main            Main             `xml:"Main"`
	Cancel    Cancel       `xml:"Cancel"`
}
type InputInvoice_Reject struct {
	Main            Main             `xml:"Main"`
	Reject    Reject      `xml:"Reject"`
}
type InputInvoice_Void struct {
	Main            Main             `xml:"Main"`
	Void    Void         `xml:"Void"`
}

type Main struct {
	AllowanceNumber        common.AllowanceNumberType      `xml:"AllowanceNumber"`
	AllowanceDate          common.DateType               `xml:"AllowanceDate"`
	AllowanceTime          common.TimeType               `xml:"AllowanceTime"`
	CurrentStatus        string                        `xml:"CurrentStatus"`
	SellerId             common.BAN    `xml:"SellerId"`
	BuyerId              common.BAN    `xml:"BuyerId"`
}

type Cancel struct{
	CancelDate common.DateType               `xml:"CancelDate"`
	CancelTime common.TimeType               `xml:"CancelTime"`
	CancelReason string `xml:"CancelReason"`
	CancelRemark string `xml:"CancelRemark"`
}

type Reject struct{
	RejectDate common.DateType               `xml:"RejectDate"`
	RejectTime common.TimeType               `xml:"RejectTime"`
	RejectReason string `xml:"RejectReason"`
	RejectRemark string `xml:"RejectRemark"`
}

type Void struct{
	VoidDate common.DateType               `xml:"VoidDate"`
	VoidTime common.TimeType               `xml:"VoidTime"`
	VoidReason string `xml:"VoidReason"`
	VoidRemark string `xml:"VoidRemark"`
}

func(c Cancel)Checked() string{
	errmsg := ""
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.InvoiceTime.Checked()
	if len(c.CancelReason)>20{
		errmsg += "作廢原因欄位超出範圍20字元錯誤!!!\t"
	}
	if len(c.CancelRemark)>200{
		errmsg += "備註欄位超出範圍200字元錯誤!!!\t"
	}
	return errmsg
}

/* E0503 營業人進項存證折讓單檔-----------------------------------------------*/
type InputAllowance struct{
	Main Allowance_Main `xml:"Main"`
	Details Details `xml:"Details"`
	Amount Amount `xml:"Amount"`
}

type InputAllowance_Cancel struct{
	Main Allowance_Main `xml:"Main"`
	Details Details `xml:"Details"`
	Amount Amount `xml:"Amount"`
	Cancel Cancel `xml:"Cancel"`
}
type InputAllowance_Void struct{
	Main Allowance_Main `xml:"Main"`
	Details Details `xml:"Details"`
	Amount Amount `xml:"Amount"`
	Void Void `xml:"Void"`
}

type Allowance_Main struct {
	AllowanceNumber        common.AllowanceNumberType   `xml:"AllowanceNumber"`
	AllowanceDate          common.DateType              `xml:"AllowanceDate"`
	CurrentStatus          string                       `xml:"CurrentStatus"`
	SellerId             common.BAN    					`xml:"SellerId"`
	BuyerId              common.BAN    					`xml:"BuyerId"`
	AllowanceType common.AllowanceType 					`xml:"AllowanceType"`
}

// Details is generated from an XSD element
type Details struct {
	ProductItem []ProductItem `xml:"ProductItem"`
}

type ProductItem struct {
	OriginalInvoiceDate    	common.DateType  `xml:"OriginalInvoiceDate"`
	OriginalInvoiceNumber  	common.InvoiceNumberType `xml:"OriginalInvoiceNumber"`
	OriginalDescription 	string 	`xml:"OriginalDescription"`
	Quantity 				float64 `xml:"Quantity"`
	UnitPrice      			float64 `xml:"UnitPrice"`
	Amount         			float64 `xml:"Amount"`
	Tax 	   				float64 `xml:"Tax"`
	AllowanceSequenceNumber string  `xml:"AllowanceSequenceNumber"`
	TaxType 	 common.TaxTypeEnum `xml:"TaxType"`
}

type Amount struct {
	TaxAmount   float64            `xml:"TaxAmount"`
	TotalAmount float64            `xml:"TotalAmount"`
}
