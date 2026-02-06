package a010

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	//"erptoturnkey-4.1/turnkey"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	"reflect"
)

/* A0101-----------------------------------------------*/
type Invoice struct {
	Head   string  `xml:"xmlns,attr"`
	Head1    string  `xml:"xmlns:xsi,attr"`	
	Head2   string  `xml:"xsi:schemaLocation,attr"`
	Main    Main    `xml:"Main"`
	Details Details `xml:"Details"`
	Amount  Amount  `xml:"Amount"`
}

func (c Invoice) View(invoiceid string) (*Invoice, string) {
	msg := ""
	var main = Main{}
	var details = Details{}
	c.Main, c.Amount = main.View(invoiceid)
	msg += c.Main.Checked()
	fmt.Println("M1",msg)
	msg += c.Amount.Checked()
	fmt.Println("m2",msg)
	c.Details = *details.View(invoiceid)
	msg += c.Details.Checked()
	if msg != "" {
		msg = "發票號碼:" + invoiceid + "[" + msg + "]\n"
	}
	return &c, msg
}

//免稅率
type Main struct {
	InvoiceNumber        common.InvoiceNumberType        `xml:"InvoiceNumber"`
	InvoiceDate          common.DateType                 `xml:"InvoiceDate"`
	InvoiceTime          common.TimeType                 `xml:"InvoiceTime"`
	Seller               common.RoleDescriptionType      `xml:"Seller"`
	Buyer                common.RoleDescriptionType      `xml:"Buyer"`
	CustomsClearanceMark common.CustomsClearanceMarkEnum `xml:"CustomsClearanceMark"`
	InvoiceType          common.InvoiceTypeEnum          `xml:"InvoiceType"`
	DonateMark           common.DonateMarkEnum           `xml:"DonateMark"`
}

// Details is generated from an XSD element
type Details struct {
	ProductItem []ProductItem `xml:"ProductItem"`
}

// ProductItem is generated from an XSD element
type ProductItem struct {
	Description    string  `xml:"Description"`
	Quantity       float64 `xml:"Quantity"`
	UnitPrice      float64 `xml:"UnitPrice"`
	TaxType 	   common.TaxTypeEnum `xml:"TaxType"`
	Amount         float64 `xml:"Amount"`
	SequenceNumber string  `xml:"SequenceNumber"`
}

//type ProductItems []ProductItem

// Amount is generated from an XSD element
type Amount struct {
	SalesAmount float64            `xml:"SalesAmount"`
	TaxType     common.TaxTypeEnum `xml:"TaxType"`
	TaxRate     common.TaxRateEnum `xml:"TaxRate"`
	TaxAmount   float64            `xml:"TaxAmount"`
	TotalAmount float64            `xml:"TotalAmount"`
}

/*A0101-----------------------------------------*/
func (c Main) View(invoicenumber string) (Main, Amount) {
	sqlstring := "SELECT TG014,TG021,'07' InvoiceType,'0' as DonateMark ,TG004,TG031,"
	sqlstring += "TG045,CASE TG017 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TG017 END TG017,TG044,TG046,TG045+TG046 FROM COPTG "
	sqlstring += "WHERE TG014=$1"
	fmt.Println(sqlstring)
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoicenumber)

	var InvoiceNumber common.InvoiceNumberType
	var InvoiceDate common.DateType
	_, InvoiceTime := common.GetCurrentTime()
	var InvoiceType common.InvoiceTypeEnum
	var DonateMark common.DonateMarkEnum
	var CustomsClearanceMark common.CustomsClearanceMarkEnum
	var buyid string
	var amount Amount
	var SalesAmount, TaxAmount, TotalAmount float64
	var TaxRate common.TaxRateEnum
	var TaxType common.TaxTypeEnum
	err := row.Scan(&InvoiceNumber, &InvoiceDate, &InvoiceType, &DonateMark, &buyid, &CustomsClearanceMark, &SalesAmount, &TaxType, &TaxRate, &TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = common.MyBan
		var Buyer = c.Buyer.Buyer(buyid)
		amount = Amount{SalesAmount, TaxType, TaxRate, TaxAmount, TotalAmount}
		c = Main{InvoiceNumber, InvoiceDate, InvoiceTime, Seller, *Buyer, CustomsClearanceMark, InvoiceType, DonateMark}
	}
	return c, amount
}
func (c Main) Checked() string {
	errmsg := ""
	ivnoerr := c.InvoiceNumber.Checked() //格式檢查
	if ivnoerr != "" {
		errmsg += ivnoerr
	} else {
		ivnoerr = common.CurrentInvoce(string(c.InvoiceNumber), string((c.InvoiceDate)[:6])) //當期發票檢查
		if ivnoerr != "" {
			errmsg += ivnoerr
		} else {
			//ivnoerr = turnkey.InvoiceRepeat("A0101", string(c.InvoiceNumber)) //重複檢查
			if ivnoerr != "" {
				errmsg += ivnoerr
			}
		}
	}
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.InvoiceTime.Checked()
	errmsg += c.CustomsClearanceMark.Checked()
	errmsg += c.InvoiceType.Checked()
	errmsg += c.DonateMark.Checked()
	errmsg += c.Seller.Checked()
	errmsg += c.Buyer.Checked()
	return errmsg
}
func (c Details) View(invoicenumber string) *Details {
	tmps := []ProductItem{}
	sqlstring := "SELECT TH005,TH008,TH012,TH013,CAST(TH003 AS INT) TH003 FROM [dbo].[COPTH] "
	sqlstring += "INNER JOIN [dbo].[COPTG] ON TH001=TG001 AND TH002=TG002 WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, invoicenumber)
	for rows.Next() {
		var Description, SequenceNumber string
		var Quantity, UnitPrice, Amount float64
		var TaxType common.TaxTypeEnum
		TaxType="1"
		err := rows.Scan(&Description, &Quantity, &UnitPrice, &Amount, &SequenceNumber)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{Description, Quantity, UnitPrice,TaxType, Amount, SequenceNumber}
			tmps = append(tmps, tmp)
		}
	}
	c.ProductItem = tmps
	return &c
}
func (c Details) Checked() string {
	errmsg := ""
	for _, val := range c.ProductItem {
		errmsg += val.Checked()
	}
	return errmsg
}
func (c ProductItem) Checked() string {
	errmsg := ""
	if c.Description == "" {
		errmsg += "品名欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Quantity).String() != "float64" {
		errmsg += "數量欄位錯誤!!!\t"
	}
	errmsg += c.TaxType.Checked()
	if reflect.TypeOf(c.UnitPrice).String() != "float64" {
		errmsg += "單價欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Amount).String() != "float64" {
		errmsg += "金額欄位錯誤!!!\t"
	}
	errmsg += common.SequenceChecked(c.SequenceNumber)
	if errmsg != "" {
		errmsg = "(" + c.SequenceNumber + ")" + errmsg
	}
	return errmsg
}
func (c Amount) View(InvoiceNumber string) *Amount {
	sqlstring := "SELECT TG045,CASE TG017 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TG017 END TG017,TG044,TG046,TG045+TG046 total FROM dbo.COPTG "
	sqlstring += "WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	fmt.Println(sqlstring)
	row := db.QueryRow(sqlstring, InvoiceNumber)
	var SalesAmount, TaxAmount, TotalAmount float64
	var TaxRate common.TaxRateEnum
	var TaxType common.TaxTypeEnum
	err := row.Scan(&SalesAmount, &TaxType, &TaxRate, &TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		c = Amount{SalesAmount, TaxType, TaxRate, TaxAmount, TotalAmount}
		fmt.Println("Amount:",c)
	}
	return &c
}
func (c Amount) Checked() string {
	errmsg := ""
	if reflect.TypeOf(c.SalesAmount).String() != "float64" {
		errmsg += "銷售額合計欄位錯誤!!!\t"
	}
	errmsg += c.TaxType.Checked()
	errmsg += c.TaxRate.Checked()
	
	if reflect.TypeOf(c.TaxAmount).String() != "float64" {
		errmsg += "營業稅額欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.TotalAmount).String() != "float64" {
		errmsg += "總計欄位錯誤!!!\t"
	}

	return errmsg
}

/* A0102 -----------------------------------------------*/
// InvoiceConfirm is generated from an XSD element
type InvoiceConfirm struct {
	Head          string                   `xml:"xmlns:xsi,attr"`
	Head1         string                   `xml:"xmlns,attr"`
	Head2         string                   `xml:"xsi:schemaLocation,attr"`
	InvoiceNumber common.InvoiceNumberType `xml:"InvoiceNumber"`
	InvoiceDate   common.DateType          `xml:"InvoiceDate"`
	BuyerID       common.BAN               `xml:"BuyerId"`
	SellerID      common.BAN               `xml:"SellerId"`
	ReceiveDate   common.DateType          `xml:"ReceiveDate"`
	ReceiveTime   common.TimeType          `xml:"ReceiveTime"`
}

func (c InvoiceConfirm) Checked() string {
	errmsg := ""
	errmsg += c.InvoiceNumber.Checked()
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.ReceiveDate.Checked()
	errmsg += c.ReceiveTime.Checked()
	return errmsg
}
