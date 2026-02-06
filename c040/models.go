package c040

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	//"erptoturnkey-4.1/turnkey"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	"math/rand"
	"reflect"
	"strconv"
	"time"
)

type Invoice struct {
	Head    string  `xml:"xmlns:xsi,attr"`
	Head1   string  `xml:"xmlns,attr"`
	Head2   string  `xml:"xsi:schemaLocation,attr"`
	Main    Main    `xml:"Main"`
	Details Details `xml:"Details"`
	Amount  Amount  `xml:"Amount"`
}

// Main is generated from an XSD element
type Main struct {
	InvoiceNumber        common.InvoiceNumberType        `xml:"InvoiceNumber"`
	InvoiceDate          common.DateType                 `xml:"InvoiceDate"`
	InvoiceTime          common.TimeType                 `xml:"InvoiceTime"`
	Seller               common.RoleDescriptionType      `xml:"Seller"`
	Buyer                common.RoleDescriptionType      `xml:"Buyer"`
	CustomsClearanceMark common.CustomsClearanceMarkEnum `xml:"CustomsClearanceMark"`
	InvoiceType          common.InvoiceTypeEnum          `xml:"InvoiceType"`
	DonateMark           common.DonateMarkEnum           `xml:"DonateMark"`
	CarrierType          common.CarrierTypeEnum          `xml:"CarrierType,omitempty"`
	CarrierId1           string                          `xml:"CarrierId1,omitempty"`
	CarrierId2           string                          `xml:"CarrierId2,omitempty"`
	PrintMark            string                          `xml:"PrintMark"`
	NPOBAN               string                          `xml:"NPOBAN,omitempty"`
	RandomNumber         string                          `xml:"RandomNumber"`
}

func (c Main) View(invoicenumber string) (Main, Amount) {
	sqlstring := "SELECT TG014,TG021,CASE TG016 WHEN '1' THEN '02' WHEN '2' THEN '01' WHEN '4' THEN '06'  WHEN '5' THEN '07' ELSE TG016 END  InvoiceType,'0' as DonateMark ,TG004,TG031,"
	sqlstring += "TG045,CASE TG017 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TG017 END TG017,TG044,TG046,TG045+TG046 FROM COPTG "
	sqlstring += "WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoicenumber)
	var InvoiceNumber common.InvoiceNumberType
	var InvoiceDate common.DateType
	_, InvoiceTime := common.GetCurrentTime()
	var InvoiceType common.InvoiceTypeEnum
	var DonateMark common.DonateMarkEnum
	var CustomsClearanceMark common.CustomsClearanceMarkEnum
	var CarrierType common.CarrierTypeEnum
	var CarrierId1, CarrierId2, NPOBAN string
	//CarrierType = "CQ0001"
	//CarrierId1 = "AC12547841254784"
	//CarrierId2 = "AC12547841254784"
	//NPOBAN = "17864"
	//PrintMark := "N"
	var buyid string
	rand.Seed((time.Now()).UnixNano())
	RandomX := rand.Intn(9999)
	RandomNumber := fmt.Sprintf("%04d", RandomX)
	var amount Amount
	var SalesAmount, TaxRate, TaxAmount, TotalAmount float64
	FreeTaxSalesAmount := 0.00
	ZeroTaxSalesAmount := 0.00
	var TaxType common.TaxTypeEnum
	err := row.Scan(&InvoiceNumber, &InvoiceDate, &InvoiceType, &DonateMark, &buyid, &CustomsClearanceMark, &SalesAmount, &TaxType, &TaxRate, &TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		DonateMark = "1"
		var Seller = common.MyBan
		var Buyer = common.RoleDescriptionType{"0000000000", "0000000000", ""}
		TaxAmount = 0
		amount = Amount{SalesAmount, FreeTaxSalesAmount, ZeroTaxSalesAmount, TaxType, TaxRate, TaxAmount, TotalAmount}
		c = Main{InvoiceNumber, InvoiceDate, InvoiceTime, Seller, Buyer, CustomsClearanceMark, InvoiceType, DonateMark, CarrierType, CarrierId1, CarrierId2, PrintMark, NPOBAN, RandomNumber}
	}
	return c, amount
}

func (c Main) View(invoicenumber string) (Main, Amount) {
	sqlstring := "SELECT TG014,TG021,'07' InvoiceType,'0' DonateMark,'Y' PrintMark ,TG004,TG031,"
	sqlstring += "TG045,CASE TG017 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TG017 END TG017,TG044,TG046,TG045 total FROM COPTG WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoicenumber)
	var InvoiceNumber common.InvoiceNumberType
	var InvoiceDate common.DateType
	InvoiceTime := common.GetCurrentTime()
	var InvoiceType common.InvoiceTypeEnum
	var DonateMark common.DonateMarkEnum
	var PrintMark string
	var CustomsClearanceMark common.CustomsClearanceMarkEnum
	var buyid string
	var amount Amount
	var SalesAmount, TaxRate, TaxAmount, TotalAmount, FreeTaxSalesAmount, ZeroTaxSalesAmount float64
	var TaxType common.TaxTypeEnum
	FreeTaxSalesAmount = 0
	ZeroTaxSalesAmount = 0
	t := time.Now().Local()
	RandomNumber := t.Format("20060102030405")
	end := len(RandomNumber)
	str := len(RandomNumber) - 4
	RandomNumber = RandomNumber[str:end]
	err := row.Scan(&InvoiceNumber, &InvoiceDate, &InvoiceType, &DonateMark, &PrintMark, &buyid, &CustomsClearanceMark, &SalesAmount, &TaxType, &TaxRate, &TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = c.Seller.View("00000")
		var Buyer = c.Buyer.View(buyid)
		amount = Amount{SalesAmount, FreeTaxSalesAmount, ZeroTaxSalesAmount, TaxType, TaxRate, TaxAmount, TotalAmount}
		c = Main{InvoiceNumber, InvoiceDate, InvoiceTime, *Seller, *Buyer, InvoiceType, DonateMark, PrintMark, RandomNumber}
	}
	return c, amount
}

func (c Invoice) ViewTest(invoiceid, replaceno string) (*Invoice, string) {
	msg := ""
	var main = Main{}
	var details = Details{}
	c.Main, c.Amount = main.ViewTest(invoiceid, replaceno)
	msg += c.Main.Checked()
	msg += c.Amount.Checked()
	c.Details = *details.View(invoiceid)
	msg += c.Details.Checked()
	if msg != "" {
		msg = "發票號碼:" + invoiceid + "[" + msg + "]\n"
	}
	return &c, msg
}

func (c Main) ViewTest(invoicenumber, replaceno string) (Main, Amount) {
	sqlstring := "SELECT TG014,TG021,CASE TG016 WHEN '1' THEN '02' WHEN '2' THEN '01' WHEN '4' THEN '06'  WHEN '5' THEN '07' ELSE TG016 END  InvoiceType,'0' as DonateMark ,TG004,TG031,"
	sqlstring += "TG045,CASE TG017 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TG017 END TG017,TG044,TG046,TG045+TG046 FROM COPTG "
	sqlstring += "WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoicenumber)
	var InvoiceNumber common.InvoiceNumberType
	var InvoiceDate common.DateType
	_, InvoiceTime := common.GetCurrentTime()
	var InvoiceType common.InvoiceTypeEnum
	var DonateMark common.DonateMarkEnum
	var CustomsClearanceMark common.CustomsClearanceMarkEnum
	var CarrierType common.CarrierTypeEnum
	var CarrierId1, CarrierId2, NPOBAN string
	CarrierType = ""
	CarrierId1 = ""
	CarrierId2 = ""
	NPOBAN = ""
	PrintMark := "Y"
	var buyid string
	rand.Seed((time.Now()).UnixNano())
	RandomX := rand.Intn(9999)
	RandomNumber := fmt.Sprintf("%04d", RandomX)
	var amount Amount
	var SalesAmount, TaxRate, TaxAmount, TotalAmount float64
	FreeTaxSalesAmount := 0.00
	ZeroTaxSalesAmount := 0.00
	var TaxType common.TaxTypeEnum
	err := row.Scan(&InvoiceNumber, &InvoiceDate, &InvoiceType, &DonateMark, &buyid, &CustomsClearanceMark, &SalesAmount, &TaxType, &TaxRate, &TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = common.MyBan
		var Buyer = common.RoleDescriptionType{"0000000000", "0000000000", ""}
		amount = Amount{SalesAmount, FreeTaxSalesAmount, ZeroTaxSalesAmount, TaxType, TaxRate, TaxAmount, TotalAmount}
		InvoiceDate = "20191114"
		InvoiceNumber = common.InvoiceNumberType(replaceno)
		c = Main{InvoiceNumber, InvoiceDate, InvoiceTime, Seller, Buyer, CustomsClearanceMark, InvoiceType, DonateMark, CarrierType, CarrierId1, CarrierId2, PrintMark, NPOBAN, RandomNumber}
	}
	return c, amount
}
func (c Main) Checked() string {
	errmsg := ""
	/*ivnoerr := c.InvoiceNumber.Checked()
	if ivnoerr != "" {
		errmsg += ivnoerr
	} else {
		ivnoerr = common.CurrentInvoce(string(c.InvoiceNumber), string((c.InvoiceDate)[:6]))
		if ivnoerr != "" {
			errmsg += ivnoerr
		} else {
			ivnoerr = turnkey.InvoiceRepeat("C0401", string(c.InvoiceNumber))
			if ivnoerr != "" {
				errmsg += ivnoerr
			}
		}
	}*/
	errmsg += c.InvoiceDate.Checked()
	errmsg += c.InvoiceTime.Checked()
	errmsg += c.Seller.Checked()
	errmsg += c.Buyer.Checked()
	errmsg += c.CustomsClearanceMark.Checked()
	errmsg += c.InvoiceType.Checked()
	errmsg += c.CarrierType.Checked(c.CarrierId1, c.CarrierId2, c.PrintMark, string(c.Buyer.Identifier))
	errmsg += common.NpoBanCheck(c.NPOBAN, string(c.DonateMark), c.PrintMark)
	/*errmsg += c.DonateMark.Checked()
	if c.PrintMark != "Y" {
		errmsg += "電子發票證明聯已列印註記錯誤!!!\t"
	}*/
	if len(c.RandomNumber) != 4 {
		errmsg += "發票防偽隨機碼錯誤,長度需等於4!!!\t"
	}
	return errmsg
}

// Details is generated from an XSD element
type Details struct {
	ProductItem []ProductItem `xml:"ProductItem"`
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
		err := rows.Scan(&Description, &Quantity, &UnitPrice, &Amount, &SequenceNumber)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{Description, Quantity, UnitPrice, Amount, SequenceNumber}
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

// ProductItem is generated from an XSD element
type ProductItem struct {
	Description    string  `xml:"Description"`
	Quantity       float64 `xml:"Quantity"`
	UnitPrice      float64 `xml:"UnitPrice"`
	Amount         float64 `xml:"Amount"`
	SequenceNumber string  `xml:"SequenceNumber"`
}

func (c ProductItem) Checked() string {
	errmsg := ""
	seq := "明細序號 " + c.SequenceNumber + " :"
	if c.Description == "" {
		errmsg += seq + "品名欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Quantity).String() != "float64" {
		errmsg += "數量欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.UnitPrice).String() != "float64" {
		errmsg += seq + "單價欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Amount).String() != "float64" {
		errmsg += seq + "金額欄位錯誤!!!\t"
	}
	if c.SequenceNumber == "" {
		errmsg += seq + "明細排列序號欄位錯誤!!!\t"
	} else {
		s, _ := strconv.Atoi(c.SequenceNumber)
		if s < 1 || s > 999 {
			errmsg += seq + "明細排列序號欄位錯誤!!!\t"
		}
	}
	return errmsg
}

// Amount is generated from an XSD element
type Amount struct {
	SalesAmount        float64            `xml:"SalesAmount"`
	FreeTaxSalesAmount float64            `xml:"FreeTaxSalesAmount"`
	ZeroTaxSalesAmount float64            `xml:"ZeroTaxSalesAmount"`
	TaxType            common.TaxTypeEnum `xml:"TaxType"`
	TaxRate            float64            `xml:"TaxRate"`
	TaxAmount          float64            `xml:"TaxAmount"`
	TotalAmount        float64            `xml:"TotalAmount"`
}

/*C0401-----------------------------------------*/
func (c Amount) View(InvoiceNumber string) *Amount {
	sqlstring := "SELECT TG045,TG017,TG044,TG046,TG045 total FROM dbo.COPTG "
	sqlstring += "WHERE TG014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, InvoiceNumber)
	var SalesAmount, TaxRate, TaxAmount, TotalAmount, FreeTaxSalesAmount, ZeroTaxSalesAmount float64
	var TaxType common.TaxTypeEnum
	FreeTaxSalesAmount = 0
	ZeroTaxSalesAmount = 0
	err := row.Scan(&SalesAmount, &TaxType, &TaxRate, &TaxAmount, &TotalAmount)
	if err != nil {
		fmt.Println(err)
	} else {
		c = Amount{SalesAmount, FreeTaxSalesAmount, ZeroTaxSalesAmount, TaxType, TaxRate, TaxAmount, TotalAmount}
	}
	return &c
}
func (c Amount) Checked() string {
	errmsg := ""
	if reflect.TypeOf(c.SalesAmount).String() != "float64" {
		errmsg += "銷售額合計欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.FreeTaxSalesAmount).String() != "float64" {
		errmsg += "免稅銷售額合計欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.ZeroTaxSalesAmount).String() != "float64" {
		errmsg += "零稅率銷售額合計欄位錯誤!!!\t"
	}
	errmsg += c.TaxType.Checked()
	if reflect.TypeOf(c.TaxRate).String() != "float64" {
		errmsg += "稅率欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.TaxAmount).String() != "float64" {
		errmsg += "營業稅額欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.TotalAmount).String() != "float64" {
		errmsg += "總計欄位錯誤!!!\t"
	}
	return errmsg
}
func (c Invoice) View(invoiceid string) (*Invoice, string) {
	msg := ""
	var main = Main{}
	var details = Details{}
	c.Main, c.Amount = main.View(invoiceid)
	msg += c.Main.Checked()
	msg += c.Amount.Checked()
	c.Details = *details.View(invoiceid)
	msg += c.Details.Checked()
	if msg != "" {
		msg = "發票號碼:" + invoiceid + "[" + msg + "]\n"
	}
	fmt.Println(msg)
	return &c, msg
}
