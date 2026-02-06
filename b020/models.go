package b020

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
)

/* B0201 -----------------------------------------------*/
type CancelAllowance struct {
	Head                  string                     `xml:"xmlns:xsi,attr"`
	Head1                 string                     `xml:"xmlns,attr"`
	Head2                 string                     `xml:"xsi:schemaLocation,attr"`
	CancelAllowanceNumber common.AllowanceNumberType `xml:"CancelAllowanceNumber"`
	AllowanceDate         common.DateType            `xml:"AllowanceDate"`
	BuyerID               common.BAN                 `xml:"BuyerId"`
	SellerID              common.BAN                 `xml:"SellerId"`
	AllowanceType         common.AllowanceTypeEnum   `xml:"AllowanceType"`
	CancelDate            common.DateType            `xml:"CancelDate"`
	CancelTime            common.TimeType            `xml:"CancelTime"`
	CancelReason          string                     `xml:"CancelReason"`
}

//買方折讓單
func (c CancelAllowance) ViewI(invoiceNumber string) *CancelAllowance {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,TI017,MODI_DATE,TI012 FROM PURTI "
	sqlstring += "WHERE TI018=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, invoiceNumber)
	var CancelAllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var SellerID common.BAN
	var CancelDate common.DateType
	var CancelReason string
	_, CancelTime := common.GetCurrentTime()
	err := row.Scan(&CancelAllowanceNumber, &AllowanceDate, &SellerID, &CancelDate, &CancelReason)
	if err != nil {
		fmt.Println(err)
	} else {
		c = CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, common.GetBanId("00000"), SellerID, CancelDate, CancelTime, CancelReason}
	}
	return &c
}

func (c CancelAllowance) ViewsI(invoiceNumber string) *[]CancelAllowance {
	var tmps []CancelAllowance
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,TI017,MODI_DATE,TI012 FROM PURTI "
	sqlstring += "WHERE TI018=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, invoiceNumber)
	for rows.Next() {
		var CancelAllowanceNumber common.AllowanceNumberType
		var AllowanceDate common.DateType
		var SellerID common.BAN
		var CancelDate common.DateType
		_, CancelTime := common.GetCurrentTime()
		var CancelReason string
		err := rows.Scan(&CancelAllowanceNumber, &AllowanceDate, &SellerID, &CancelDate, &CancelTime, &CancelReason)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, common.GetBanId("00000"), SellerID, CancelDate, CancelTime, CancelReason}
			tmps = append(tmps, tmp)
		}
	}
	return &tmps
}

func (c CancelAllowance) ViewA(allowanceNumber string) *CancelAllowance {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI003,TI017,MODI_DATE,TI012 FROM PURTI "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var CancelAllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var SellerID common.BAN
	var CancelDate common.DateType
	_, CancelTime := common.GetCurrentTime()
	var CancelReason string
	err := row.Scan(&CancelAllowanceNumber, &AllowanceDate, &SellerID, &CancelDate, &CancelReason)
	if err != nil {
		fmt.Println(err)
	} else {
		c = CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, common.SellerId, SellerID, CancelDate, CancelTime, CancelReason}
	}
	return &c
}

func (c CancelAllowance) Checked() string {
	errmsg := ""
	errmsg += c.CancelAllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.AllowanceType.Checked()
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

/* B0202 -----------------------------------------------*/
type CancelAllowanceConfirm struct {
	Head                  string                     `xml:"xmlns:xsi,attr"`
	Head1                 string                     `xml:"xmlns,attr"`
	Head2                 string                     `xml:"xsi:schemaLocation,attr"`
	CancelAllowanceNumber common.AllowanceNumberType `xml:"CancelAllowanceNumber"`
	AllowanceDate         common.DateType            `xml:"AllowanceDate"`
	BuyerID               common.BAN                 `xml:"BuyerId"`
	SellerID              common.BAN                 `xml:"SellerId"`
	AllowanceType         common.AllowanceTypeEnum   `xml:"AllowanceType"`
	CancelDate            common.DateType            `xml:"CancelDate"`
	CancelTime            common.TimeType            `xml:"CancelTime"`
}

func (c CancelAllowanceConfirm) Checked() string {
	errmsg := ""
	errmsg += c.CancelAllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.AllowanceType.Checked()
	errmsg += c.CancelDate.Checked()
	errmsg += c.CancelTime.Checked()
	return errmsg
}
