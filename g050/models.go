package g050

import (
	"database/sql"
	"erptoturnkey-4.1/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
)

/* D0501 -----------------------------------------------*/
type CancelAllowance struct {
	Head                  string                     `xml:"xmlns:xsi,attr"`
	Head1                 string                     `xml:"xmlns,attr"`
	Head2                 string                     `xml:"xsi:schemaLocation,attr"`
	CancelAllowanceNumber common.AllowanceNumberType `xml:"CancelAllowanceNumber"`
	AllowanceType 		  common.AllowanceType       `xml:"AllowanceType"`
	AllowanceDate         common.DateType            `xml:"AllowanceDate"`
	BuyerID               common.BAN                 `xml:"BuyerId"`
	SellerID              common.BAN                 `xml:"SellerId"`
	CancelDate            common.DateType            `xml:"CancelDate"`
	CancelTime            common.TimeType            `xml:"CancelTime"`
	CancelReason          string                     `xml:"CancelReason"`
}

func (c CancelAllowance) View(allowanceNumber string) *CancelAllowance {
	sqlstring := "SELECT TI001+'-'+TI002 TI001,TI034,MODI_DATE, TI023 FROM [dbo].[COPTI] "
	sqlstring += "WHERE TI001+'-'+TI002=$1"
	db, _ := sql.Open("mssql", common.Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, allowanceNumber)
	var CancelAllowanceNumber common.AllowanceNumberType
	var AllowanceDate common.DateType
	var CancelDate common.DateType
	var CancelReason string
	err := row.Scan(&CancelAllowanceNumber, &AllowanceDate, &CancelDate, &CancelReason)
	if err != nil {
		fmt.Println(err)
	} else {
		BuyId := "0000000000"
		_, CancelTime := common.GetCurrentTime()
		c = CancelAllowance{"", "", "", CancelAllowanceNumber, AllowanceDate, common.BAN(BuyId), common.BAN(common.SellerId), CancelDate, common.TimeType(CancelTime), CancelReason}
	}
	return &c
}

func (c CancelAllowance) Checked() string {
	errmsg := ""
	errmsg += c.CancelAllowanceNumber.Checked()
	errmsg += c.AllowanceDate.Checked()
	errmsg += c.SellerID.Checked()
	errmsg += c.BuyerID.Checked()
	errmsg += c.CancelDate.Checked()
	errmsg += c.CancelTime.Checked()
	counts := len([]rune(c.CancelReason))
	if counts < 1 || counts > 20 {
		errmsg += "總備註欄位錯誤,長度需小於等於20!!!\t"
	}
	if errmsg != "" {
		errmsg = string(c.CancelAllowanceNumber) + errmsg + "\n"
	}
	return errmsg
}
