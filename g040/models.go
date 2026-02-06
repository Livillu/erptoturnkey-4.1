package g040

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	"reflect"
	//"strings"
	//"time"
)

/* D0401 -----------------------------------------------*/
type Allowance struct {
	Head    string  `xml:"xmlns:xsi,attr"`
	Head1   string  `xml:"xmlns,attr"`
	Head2   string  `xml:"xsi:schemaLocation,attr"`
	Main    Main    `xml:"Main"`
	Details Details `xml:"Details"`
	Amount  Amount  `xml:"Amount"`
}

func (c Allowance) View(allowanceNumber string) (*Allowance, string) {
	msg := ""
	var nain = Main{}
	var details = Details{}
	var amount = Amount{}
	c.Main = *nain.View(allowanceNumber)
	msg += c.Main.Checked()
	c.Details = *details.View(allowanceNumber)
	msg += c.Details.Checked()
	c.Amount = *amount.View(allowanceNumber)
	msg += c.Amount.Checked()
	if msg != "" {
		msg = "折讓證明單號碼:" + allowanceNumber + "[" + msg + "]\n"
	}
	return &c, msg
}

// Main is generated from an XSD element
type Main struct {
	AllowanceNumber common.AllowanceNumberType `xml:"AllowanceNumber"`
	AllowanceDate   common.DateType            `xml:"AllowanceDate"`
	Seller          common.RoleDescriptionType `xml:"Seller"`
	Buyer           common.RoleDescriptionType `xml:"Buyer"`
	AllowanceType   common.AllowanceTypeEnum   `xml:"AllowanceType"`
}

func (c Main) View(allowanceNumber string) *Main {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,'2' InvoiceType,TI004 FROM [dbo].[COPTI] "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var AllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var AllowanceType common.AllowanceTypeEnum
	var buyerid string
	err := row.Scan(&AllowanceNumber, &AllowanceDate, &AllowanceType, &buyerid)
	if err != nil {
		fmt.Println(err)
	} else {
		var Seller = c.Seller.Seller("00000")
		var Buyer = c.Buyer.Buyer(buyerid)
		c = Main{AllowanceNumber, AllowanceDate, *Seller, *Buyer, AllowanceType}
	}
	return &c
}
func (c Main) Checked() string {
	errmsg := ""
	errmsg += c.AllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	sellmsg := c.Seller.Checked()
	if sellmsg != "" {
		errmsg += sellmsg
	}
	buymsg := c.Buyer.Checked()
	if buymsg != "" {
		errmsg += buymsg
	}
	errmsg += c.AllowanceType.Checked()
	return errmsg
}

type Details struct {
	ProductItem []ProductItem `xml:"ProductItem"`
}

func (c Details) View(allowanceNumber string) *Details {
	tmps := []ProductItem{}
	//取消退單
	sqlstring := "SELECT TI017,TI014,TJ005,TJ007,TJ011,TJ033,TJ034,TJ003,CASE TI013 WHEN '2' THEN '1' WHEN '3' THEN '2' WHEN '4' THEN '3' ELSE TI013 END TG017 FROM dbo.COPTJ "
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
		var Quantity, UnitPrice, Amount, Tax float64
		err := rows.Scan(&OriginalInvoiceDate, &OriginalInvoiceNumber, &OriginalDescription, &Quantity, &UnitPrice, &Amount, &Tax, &AllowanceSequenceNumber, &TaxType)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := ProductItem{OriginalInvoiceDate, OriginalInvoiceNumber, OriginalDescription, Quantity, UnitPrice, Amount, Tax, common.StrTnumber(AllowanceSequenceNumber), TaxType}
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
	OriginalInvoiceDate     common.DateType          `xml:"OriginalInvoiceDate"`
	OriginalInvoiceNumber   common.InvoiceNumberType `xml:"OriginalInvoiceNumber"`
	OriginalDescription     string                   `xml:"OriginalDescription"`
	Quantity                float64                  `xml:"Quantity"`
	UnitPrice               float64                  `xml:"UnitPrice"`
	Amount                  float64                  `xml:"Amount"`
	Tax                     float64                  `xml:"Tax"`
	AllowanceSequenceNumber string                   `xml:"AllowanceSequenceNumber"`
	TaxType                 common.TaxTypeEnum       `xml:"TaxType"`
}

func (c ProductItem) Checked() string {
	errmsg := ""
	errmsg += c.OriginalInvoiceDate.Checked()
	errmsg += c.OriginalInvoiceNumber.Checked()
	if c.OriginalDescription == "" || len(c.OriginalDescription)>500 {
		errmsg += "原品名欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Quantity).String() != "float64" {
		errmsg += "數量欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.UnitPrice).String() != "float64" {
		errmsg += "單價欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Amount).String() != "float64" {
		errmsg += "金額欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.Tax).String() != "float64" {
		errmsg += "營業稅額欄位錯誤!!!\t"
	}
	errmsg += common.SequenceChecked(c.AllowanceSequenceNumber)
	errmsg += c.TaxType.Checked()
	return errmsg
}

// Amount is generated from an XSD element
type Amount struct {
	TaxAmount   float64 `xml:"TaxAmount"`
	TotalAmount float64 `xml:"TotalAmount"`
}

func (c Amount) View(allowanceNumber string) *Amount {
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
}
func (c Amount) Checked() string {
	errmsg := ""
	if reflect.TypeOf(c.TaxAmount).String() != "float64" {
		errmsg += "營業稅額欄位錯誤!!!\t"
	}
	if reflect.TypeOf(c.TotalAmount).String() != "float64" {
		errmsg += "總計欄位錯誤!!!\t"
	}
	return errmsg
}
