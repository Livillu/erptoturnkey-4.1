package b050

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
)

/* B0501 -----------------------------------------------*/
type CancelAllowance struct {
	Head                  string                     `xml:"xmlns:xsi,attr"`
	Head1                 string                     `xml:"xmlns,attr"`
	Head2                 string                     `xml:"xsi:schemaLocation,attr"`
	CancelAllowanceNumber common.AllowanceNumberType `xml:"CancelAllowanceNumber"`
	AllowanceDate         common.DateType            `xml:"AllowanceDate"`
	BuyerID               common.BAN                 `xml:"BuyerId"`
	SellerID              common.BAN                 `xml:"SellerId"`
	CancelDate            common.DateType            `xml:"CancelDate"`
	CancelTime            common.TimeType            `xml:"CancelTime"`
	CancelReason          string                     `xml:"CancelReason"`
}

//賣方方折讓單---------------------------------------------------------------------------------
func (c CancelAllowance) ViewSellerA(allowanceNumber string) *CancelAllowance {
	sqlstring := "SELECT TI001+'-'+TI002,MODI_DATE,TI015,TI023 FROM [dbo].[COPTI] WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var CancelAllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var BuyerID common.BAN
	CancelDate, CancelTime := common.GetCurrentTime()
	var CancelReason string
	err := row.Scan(&CancelAllowanceNumber, &AllowanceDate, &BuyerID, &CancelReason)
	if err != nil {
		fmt.Println(err)
	} else {
		c = CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, BuyerID, common.SellerId, CancelDate, CancelTime, CancelReason}
	}
	return &c
}
func (c CancelAllowance) ViewSellerI(invoiceNumber string) *CancelAllowance {
	sqlstring := "SELECT TI001+'-'+TI002,MODI_DATE,TI015,TI023 FROM [dbo].[COPTI] WHERE TI014=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoiceNumber)
	var CancelAllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var BuyerID common.BAN
	CancelDate, CancelTime := common.GetCurrentTime()
	var CancelReason string
	err := row.Scan(&CancelAllowanceNumber, &AllowanceDate, &BuyerID, &CancelReason)
	if err != nil {
		fmt.Println(err)
	} else {
		c = CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, BuyerID, common.SellerId, CancelDate, CancelTime, CancelReason}
	}
	return &c
}

//買方折讓單---------------------------------------------------------------------------------
func (c CancelAllowance) ViewBuyA(allowanceNumber string) *CancelAllowance {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,TI017,TI012 FROM PURTI "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var CancelAllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var SellerID common.BAN
	CancelDate, CancelTime := common.GetCurrentTime()
	var CancelReason string
	err := row.Scan(&CancelAllowanceNumber, &AllowanceDate, &SellerID, &CancelReason)
	if err != nil {
		fmt.Println(err)
	} else {
		buyerid := "12345678"
		var Buyer common.RoleDescriptionType
		Buyer.Buyer(buyerid)
		c = CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, Buyer.Identifier, SellerID, CancelDate, CancelTime, CancelReason}
	}
	return &c
}
func (c CancelAllowance) ViewBuyI(invoiceNumber string) *[]CancelAllowance {
	var tmps []CancelAllowance
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,TI017,TI012 FROM PURTI "
	sqlstring += "WHERE TI018=$1"
	CancelDate, CancelTime := common.GetCurrentTime()
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, invoiceNumber)
	for rows.Next() {
		var CancelAllowanceNumber common.AllowanceNumberType
		var AllowanceDate common.DateType
		var SellerID common.BAN
		var CancelReason string
		err := rows.Scan(&CancelAllowanceNumber, &AllowanceDate, &SellerID, &CancelReason)
		if err != nil {
			fmt.Println(err)
		} else {
			buyerid := "12345678"
			var Buyer common.RoleDescriptionType
			Buyer.Buyer(buyerid)
			tmp := CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, Buyer.Identifier, SellerID, CancelDate, CancelTime, CancelReason}
			tmps = append(tmps, tmp)
		}
	}
	return &tmps
}

func (c CancelAllowance) Checked() string {
	errmsg := ""
	errmsg += c.CancelAllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.CancelDate.Checked()
	errmsg += c.CancelTime.Checked()
	counts := len([]rune(c.CancelReason))
	if counts < 1 || counts > 20 {
		errmsg += "作廢原因欄位錯誤,長度不為空需小於等於20!!!\t"
	}
	if errmsg != "" {
		errmsg = "[" + string(c.CancelAllowanceNumber) + "]:" + errmsg
	}
	return errmsg
}
