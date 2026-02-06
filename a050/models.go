package a050

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	//"strconv"
	//"strings"
	//"time"
)

/* A0501 -----------------------------------------------*/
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

func (c CancelInvoice) View(invoiceid, cancelReason string) *CancelInvoice {
	sqlstring := "SELECT TG014,TG021,TG015,MODI_DATE,TG027 FROM [dbo].[COPTG] "
	sqlstring += "WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoiceid)
	var TG014, TG021, TG015, MODI_DATE, TG027 string
	ML007 := common.BAN(common.SellerId)
	_, MODI_TIME := common.GetCurrentTime()
	err := row.Scan(&TG014, &TG021, &TG015, &MODI_DATE, &TG027)
	if err != nil {
		fmt.Println(err)
	} else {
		TG027 = cancelReason
		c = CancelInvoice{"", "", "", common.InvoiceNumberType(TG014), common.DateType(TG021), common.BAN(TG015), ML007, common.DateType(MODI_DATE), MODI_TIME, TG027}
	}
	return &c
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
		errmsg += "作廢原因欄位錯誤,長度不為空需小於等於20!!!\t"
	}
	if errmsg != "" {
		errmsg = "[" + string(c.CancelInvoiceNumber) + "]:" + errmsg
	}
	return errmsg
}
