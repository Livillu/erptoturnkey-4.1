package f070

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
)

/* C0701 -----------------------------------------------*/
type VoidInvoice struct {
	Head              string                   `xml:"xmlns:xsi,attr"`
	Head1             string                   `xml:"xmlns,attr"`
	Head2             string                   `xml:"xsi:schemaLocation,attr"`
	VoidInvoiceNumber common.InvoiceNumberType `xml:"VoidInvoiceNumber"`
	InvoiceDate       common.DateType          `xml:"InvoiceDate"`
	BuyerID           common.BAN               `xml:"BuyerId"`
	SellerID          common.BAN               `xml:"SellerId"`
	VoidDate          common.DateType          `xml:"VoidDate"`
	VoidTime          common.TimeType          `xml:"VoidTime"`
	VoidReason        string                   `xml:"VoidReason"`
}

func (c VoidInvoice) View(invoicenumber, reason string) VoidInvoice {
	sqlstring := "SELECT TG014,TG021 FROM COPTG WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoicenumber)
	fmt.Println(sqlstring)
	var VoidInvoiceNumber common.InvoiceNumberType
	var InvoiceDate common.DateType
	CurrentDate, CurrentTime := common.GetCurrentTime()
	err := row.Scan(&VoidInvoiceNumber, &InvoiceDate)
	if err != nil {
		fmt.Println(err)
	} else {
		var BuyerId = "0000000000"
		c = VoidInvoice{"", "", "", VoidInvoiceNumber, InvoiceDate, common.BAN(BuyerId), common.BAN(common.SellerId), CurrentDate, CurrentTime, reason}
	}
	return c
}
func (c VoidInvoice) Checked() string {
	errmsg := ""
	errmsg += c.VoidInvoiceNumber.Checked()
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.VoidDate.Checked()
	errmsg += c.VoidTime.Checked()
	counts := len([]rune(c.VoidReason))
	if counts < 1 || counts > 20 {
		errmsg += "發票退回原因欄位錯誤,長度不為空需小於等於20!!!\t"
	}
	return errmsg
}
