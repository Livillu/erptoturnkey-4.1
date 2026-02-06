package a020

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
)

/* A0201 -----------------------------------------------*/
type CancelInvoice struct {
	Head                string                   `xml:"xmlns:xsi,attr"`
	Head1               string                   `xml:"xmlns,attr"`
	Head2               string                   `xml:"xsi:schemaLocation,attr"`
	CancelInvoiceNumber common.InvoiceNumberType `xml:"CancelInvoiceNumber"`
	InvoiceDate         common.DateType          `xml:"InvoiceDate"`
	BuyerID             common.BAN               `xml:"BuyerId"`
	SellerID            common.BAN               `xml:"SellerId"`
	CancelDate          common.DateType          `xml:"CancelDate"`
	CancelTime          common.TimeType          `xml:"CancelTime"`
	CancelReason        string                   `xml:"CancelReason"`
}

func (c CancelInvoice) View(invoiceid string) (*CancelInvoice, string) {
	sqlstring := "SELECT TG014,TG021,TG015,(SELECT TOP 1 ML007 FROM CMSML),TG027 FROM [dbo].[COPTG] "
	sqlstring += "WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoiceid)
	var TG014, TG021, TG015, ML007, TG027 string
	MODI_DATE, MODI_TIME := common.GetCurrentTime()
	err := row.Scan(&TG014, &TG021, &TG015, &ML007, &TG027)
	if err != nil {
		fmt.Println(err)
	} else {
		TG027 = "test elect"
		c = CancelInvoice{"", "", "", common.InvoiceNumberType(TG014), common.DateType(TG021), common.BAN(TG015), common.BAN(ML007), MODI_DATE, MODI_TIME, TG027}
	}
	fmt.Println(c)
	msg := c.Checked()
	if msg != "" {
		msg = "發票號碼[" + invoiceid + "]:" + msg + "\n"
		fmt.Println(msg)
	}
	return &c, msg
}
func (c CancelInvoice) Checked() string {
	errmsg := ""
	errmsg += c.CancelInvoiceNumber.Checked()
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.CancelDate.Checked()
	errmsg += c.CancelTime.Checked()
	counts := len([]rune(c.CancelReason))
	if counts < 1 || counts > 20 {
		errmsg += "取消原因欄位錯誤,長度不為空需小於等於20!!!\t"
	}
	return errmsg
}

/* A0202 -----------------------------------------------*/
type CancelInvoiceConfirm struct {
	Head                string                   `xml:"xmlns:xsi,attr"`
	Head1               string                   `xml:"xmlns,attr"`
	Head2               string                   `xml:"xsi:schemaLocation,attr"`
	CancelInvoiceNumber common.InvoiceNumberType `xml:"CancelInvoiceNumber"`
	InvoiceDate         common.DateType          `xml:"InvoiceDate"`
	BuyerID             common.BAN               `xml:"BuyerId"`
	SellerID            common.BAN               `xml:"SellerId"`
	CancelDate          common.DateType          `xml:"CancelDate"`
	CancelTime          common.TimeType          `xml:"CancelTime"`
}

func (c CancelInvoiceConfirm) Checked() string {
	errmsg := ""
	errmsg += c.CancelInvoiceNumber.Checked()
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.CancelDate.Checked()
	errmsg += c.CancelTime.Checked()
	return errmsg
}
