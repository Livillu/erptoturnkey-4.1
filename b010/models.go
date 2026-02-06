package b010

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	"reflect"
	//"strconv"
	//"time"
)

/* B0101-----------------------------------------------*/
// Allowance is generated from an XSD element
type Allowance struct {
	Head    string  `xml:"xmlns:xsi,attr"`
	Head1   string  `xml:"xmlns,attr"`
	Head2   string  `xml:"xsi:schemaLocation,attr"`
	Main    Main    `xml:"Main"`
	Details Details `xml:"Details"`
	Amount  Amount  `xml:"Amount"`
}

type Main struct {
	AllowanceNumber common.AllowanceNumberType `xml:"AllowanceNumber"`
	AllowanceDate   common.DateType            `xml:"AllowanceDate"`
	Seller          common.RoleDescriptionType `xml:"Seller"`
	Buyer           common.RoleDescriptionType `xml:"Buyer"`
	AllowanceType   common.AllowanceTypeEnum   `xml:"AllowanceType"`
}

/*
func (c Main) View(allowanceNumber string) (Main, Amount, string) {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,'2' AllowanceType,TI004,TI038,TI037,CASE TI013 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TI013 END TG017 FROM [dbo].[COPTI] "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var AllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var AllowanceType common.AllowanceTypeEnum
	var buyerid, TaxType string
	var amount = Amount{}
	var TaxAmount, TotalAmount float64
	err := row.Scan(&AllowanceNumber, &AllowanceDate, &AllowanceType, &buyerid, &TaxAmount, &TotalAmount, &TaxType)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = c.Seller.View("00000")
		var Buyer = c.Buyer.View(buyerid)
		c = Main{AllowanceNumber, AllowanceDate, *Seller, *Buyer, AllowanceType}
		amount = Amount{TaxAmount, TotalAmount}
	}
	return c, amount, TaxType
}
*/
func (c Main) Checked() string {
	errmsg := ""
	errmsg += c.AllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	errmsg += c.Seller.Checked()
	errmsg += c.Buyer.Checked()
	errmsg += c.AllowanceType.Checked()
	return errmsg
}

type Details struct {
	ProductItem []ProductItem `xml:"ProductItem"`
}

func (c Details) Checked() string {
	errmsg := ""
	for _, val := range c.ProductItem {
		errmsg += val.Checked()
	}
	return errmsg
}

// ProductItem is generated from an XSD element
type ProductItem struct {
	OriginalInvoiceDate     common.DateType          `xml:"OriginalInvoiceDate"`
	OriginalInvoiceNumber   common.InvoiceNumberType `xml:"OriginalInvoiceNumber"`
	OriginalDescription     string                   `xml:"OriginalDescription"`
	Quantity                float64                  `xml:"Quantity"`
	UnitPrice               float64                  `xml:"UnitPrice"`
	Amount                  uint64                  `xml:"Amount"`
	Tax                     uint64                  `xml:"Tax"`
	AllowanceSequenceNumber string                   `xml:"AllowanceSequenceNumber"`
	TaxType                 common.TaxTypeEnum       `xml:"TaxType"`
}

func (c ProductItem) Checked() string {
	errmsg := ""
	errmsg += c.OriginalInvoiceDate.Checked()
	errmsg += c.OriginalInvoiceNumber.Checked()
	errmsg += c.TaxType.Checked()
	if c.OriginalDescription == "" {
		errmsg += "原品名欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Quantity).String() != "float64" {
		errmsg += "數量欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.UnitPrice).String() != "float64" {
		errmsg += "單價欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Amount).String() != "uint64" {
		errmsg += "金額欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Tax).String() != "uint64" {
		errmsg += "營業稅額欄位錯誤!!!\t"
	}
	errmsg += common.SequenceChecked(c.AllowanceSequenceNumber)
	if errmsg != "" {
		errmsg = "(" + c.AllowanceSequenceNumber + ")" + errmsg + "\n"
	}
	return errmsg
}

// Amount is generated from an XSD element
type Amount struct {
	TaxAmount   uint64 `xml:"TaxAmount"`
	TotalAmount uint64 `xml:"TotalAmount"`
}

func (c Amount) Checked() string {
	errmsg := ""
	if reflect.TypeOf(c.TaxAmount).String() != "uint64" {
		errmsg += "營業稅額欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.TotalAmount).String() != "uint64" {
		errmsg += "總計欄位錯誤!!!\t"
	}
	return errmsg
}

//
//賣方方折讓單---------------------------------------------------------------------------------
func (c Allowance) ViewSeller(allowanceNumber string) (*Allowance, string) {
	msg := ""
	var main = Main{}
	var details = Details{}
	var taxtype string
	c.Main, c.Amount, taxtype = main.ViewSellerA(allowanceNumber)
	msg += c.Main.Checked()
	c.Details = *details.ViewSeller(allowanceNumber, taxtype)
	msg += c.Details.Checked()
	msg += c.Amount.Checked()
	if msg != "" {
		msg = "折讓證明單號碼:" + allowanceNumber + "[" + msg + "]\n"
	}
	fmt.Println(msg)
	return &c, msg
}
func (c Main) ViewSellerA(allowanceNumber string) (Main, Amount, string) {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,'2' AllowanceType,TI004,TI038,TI037,CASE TI013 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TI013 END TG017 FROM [dbo].[COPTI] "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var AllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var AllowanceType common.AllowanceTypeEnum
	var buyerid, TaxType string
	var amount = Amount{}
	var TaxAmount, TotalAmount float64
	err := row.Scan(&AllowanceNumber, &AllowanceDate, &AllowanceType, &buyerid, &TaxAmount, &TotalAmount, &TaxType)
	if err != nil {
		fmt.Println(err)
	} else {
		var Buyer = c.Buyer.Buyer(buyerid)
		c = Main{AllowanceNumber, AllowanceDate, common.MyBan, *Buyer, AllowanceType}
		amount = Amount{TaxAmount, TotalAmount}
	}
	return c, amount, TaxType
}
func (c Main) ViewSellerI(invoiceNumber string) (Main, Amount, string) {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,'2' AllowanceType,TI004,TI038,TI037,CASE TI013 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TI013 END TG017 FROM [dbo].[COPTI] "
	sqlstring += "WHERE TI014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoiceNumber)
	var AllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var AllowanceType common.AllowanceTypeEnum
	var buyerid, TaxType string
	var amount = Amount{}
	var TaxAmount, TotalAmount float64
	err := row.Scan(&AllowanceNumber, &AllowanceDate, &AllowanceType, &buyerid, &TaxAmount, &TotalAmount, &TaxType)
	if err != nil {
		fmt.Println(err)
	} else {
		var Buyer = c.Buyer.Buyer(buyerid)
		c = Main{AllowanceNumber, AllowanceDate, common.MyBan, *Buyer, AllowanceType}
		amount = Amount{TaxAmount, TotalAmount}
	}
	return c, amount, TaxType
}
func (c Details) ViewSeller(allowanceNumber, taxtype string) *Details {
	tmps := []ProductItem{}
	//取消退單
	sqlstring := "SELECT TI017,TI014,TJ005,TJ007,TJ011,TJ033,TJ034,CAST(TJ003 AS INT) TJ003 FROM dbo.COPTJ "
	sqlstring += "INNER JOIN dbo.COPTI ON COPTJ.TJ001=COPTI.TI001 AND COPTJ.TJ002=COPTI.TI002 "
	sqlstring += "WHERE TJ001+'-'+TJ002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, allowanceNumber)
	for rows.Next() {
		var OriginalInvoiceDate common.DateType
		var OriginalInvoiceNumber common.InvoiceNumberType
		var OriginalDescription, AllowanceSequenceNumber string
		var TaxType common.TaxTypeEnum
		TaxType = common.TaxTypeEnum(taxtype)
		var Quantity, UnitPrice, Amount, Tax float64
		err := rows.Scan(&OriginalInvoiceDate, &OriginalInvoiceNumber, &OriginalDescription, &Quantity, &UnitPrice, &Amount, &Tax, &AllowanceSequenceNumber)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{OriginalInvoiceDate, OriginalInvoiceNumber, OriginalDescription, Quantity, UnitPrice, Amount, Tax, AllowanceSequenceNumber, TaxType}
			tmps = append(tmps, tmp)
			fmt.Println("tmp", tmp)
		}
	}
	c.ProductItem = tmps
	return &c
}

/*func (c Amount) ViewSeller(allowanceNumber string) *Amount {
	sqlstring := "SELECT TI038,TI037 FROM [dbo].[COPTI] WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var TaxAmount, TotalAmount float64
	err := row.Scan(&TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		c = Amount{TaxAmount, TotalAmount}
	}
	return &c
}*/

//買方折讓單---------------------------------------------------------------------------------
func (c Allowance) ViewBuyer(allowanceNumber string) (*Allowance, string) {
	msg := ""
	var main = Main{}
	var details = Details{}
	var taxtype string
	c.Main, c.Amount, taxtype = main.ViewBuyA(allowanceNumber)
	msg += c.Main.Checked()
	c.Details = *details.ViewBuyer(allowanceNumber, taxtype)
	msg += c.Details.Checked()
	msg += c.Amount.Checked()
	if msg != "" {
		msg = "折讓證明單號碼:" + allowanceNumber + "[" + msg + "]\n"
	}
	fmt.Println(msg)
	return &c, msg
}
func (c Main) ViewBuyA(allowanceNumber string) (Main, Amount, string) {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,'1' AllowanceType,TI017,TI029,TI028,CASE TI009 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TI009 END TG017 FROM [dbo].[PURTI] "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var AllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var AllowanceType common.AllowanceTypeEnum
	var Sellerid, TaxType string
	var amount = Amount{}
	var TaxAmount, TotalAmount float64
	err := row.Scan(&AllowanceNumber, &AllowanceDate, &AllowanceType, &Sellerid, &TaxAmount, &TotalAmount, &TaxType)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = c.Seller.Seller(Sellerid)
		fmt.Println("Seller:", Seller)
		c = Main{AllowanceNumber, AllowanceDate, *Seller, common.MyBan, AllowanceType}
		amount = Amount{TaxAmount, TotalAmount}
	}
	return c, amount, TaxType
}

func (c Main) ViewBuyI(allowanceNumber string) (Main, Amount, string) {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,'1' AllowanceType,TI017,TI029,TI028,CASE TI009 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TI009 END TG017 FROM [dbo].[PURTI] "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var AllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var AllowanceType common.AllowanceTypeEnum
	var Sellerid, TaxType string
	var amount = Amount{}
	var TaxAmount, TotalAmount float64
	err := row.Scan(&AllowanceNumber, &AllowanceDate, &AllowanceType, &Sellerid, &TaxAmount, &TotalAmount, &TaxType)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = c.Seller.Seller(Sellerid)
		c = Main{AllowanceNumber, AllowanceDate, *Seller, common.MyBan, AllowanceType}
		amount = Amount{TaxAmount, TotalAmount}
	}
	return c, amount, TaxType
}

func (c Details) ViewBuyer(allowanceNumber, taxtype string) *Details {
	tmps := []ProductItem{}
	//取消退單
	sqlstring := "SELECT TI023,TI018,TJ005,TJ009,TJ008,TJ032,CAST(TJ033 AS INT) TJ033,CAST(TJ003 AS INT) TJ003 FROM dbo.PURTJ "
	sqlstring += "INNER JOIN dbo.PURTI ON PURTJ.TJ001=PURTI.TI001 AND PURTJ.TJ002=PURTI.TI002 "
	sqlstring += "WHERE TJ001+'-'+TJ002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, allowanceNumber)
	for rows.Next() {
		var OriginalInvoiceDate common.DateType
		var OriginalInvoiceNumber common.InvoiceNumberType
		var OriginalDescription, AllowanceSequenceNumber string
		var TaxType common.TaxTypeEnum
		TaxType = common.TaxTypeEnum(taxtype)
		var Quantity, UnitPrice, Amount, Tax float64
		err := rows.Scan(&OriginalInvoiceDate, &OriginalInvoiceNumber, &OriginalDescription, &Quantity, &UnitPrice, &Amount, &Tax, &AllowanceSequenceNumber)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{OriginalInvoiceDate, OriginalInvoiceNumber, OriginalDescription, Quantity, UnitPrice, Amount, Tax, AllowanceSequenceNumber, TaxType}
			tmps = append(tmps, tmp)
			fmt.Println("tmp", tmp)
		}
	}
	c.ProductItem = tmps
	return &c
}

/* B0102 -----------------------------------------------*/
// AllowanceConfirm is generated from an XSD element
type AllowanceConfirm struct {
	Head            string                     `xml:"xmlns:xsi,attr"`
	Head1           string                     `xml:"xmlns,attr"`
	Head2           string                     `xml:"xsi:schemaLocation,attr"`
	AllowanceNumber common.AllowanceNumberType `xml:"AllowanceNumber"`
	AllowanceDate   common.DateType            `xml:"AllowanceDate"`
	BuyerID         common.BAN                 `xml:"BuyerId"`
	SellerID        common.BAN                 `xml:"SellerId"`
	ReceiveDate     common.DateType            `xml:"ReceiveDate"`
	ReceiveTime     common.TimeType            `xml:"ReceiveTime"`
	AllowanceType   common.AllowanceTypeEnum   `xml:"AllowanceType"`
}

func (c AllowanceConfirm) Checked() string {
	errmsg := ""
	errmsg += c.AllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.ReceiveDate.Checked()
	errmsg += c.ReceiveTime.Checked()
	errmsg += c.AllowanceType.Checked()
	if errmsg != "" {
		errmsg = "折讓確認單[" + string(c.AllowanceNumber) + "]:" + errmsg
	}
	return errmsg
}
