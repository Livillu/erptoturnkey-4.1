package a010

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"fmt"
	"io/ioutil"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/tealeg/xlsx"
	"strconv"
)

//整批上傳===============================================================
func FA0101S(c *gin.Context) {
	A0101S("202512")
}

func A0101S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "2"

	results := common.InvoiceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		errmsg += A0101Erp(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

//Erp匯入
func A0101Erp(invoiceid string) string {
	var invoice = Invoice{}
	tmp, errmsg := invoice.View(invoiceid)
	fmt.Println(tmp)
	fmt.Println(errmsg)
	if errmsg == "" {
		errmsg = A0101ToXmls(*tmp)
	}
	return errmsg
}

func A0101ToXmls(invoice Invoice) string {
	Mig := "A0101"
	errmsg := ""
	if string(invoice.Main.InvoiceNumber) != "" {
		invoice.Head = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		invoice.Head1 = "http://www.w3.org/2001/XMLSchema-instance"
		invoice.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(invoice); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			//fsname := Mig + "-" + string(invoice.Main.InvoiceNumber) + ".xml"
			ioutil.WriteFile("A0101.xml", tmp, 0644)
			//ioutil.WriteFile(migpath+fsname, tmp, 0644)
			//errmsg += turnkey.InvoiceInsert(Mig, string(invoice.Main.InvoiceNumber))
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}

//xlsx匯入
func A0101InvoiceXlsx(excelFileName string) string {
	errmsg := ""
	//excelFileName = "/home/tealeg/foo.xlsx"
	xlFile, err := xlsx.OpenFile(excelFileName)
	if err != nil {
		errmsg = "路徑不存在!!!!!"
	} else {
		var main Main
		var amount Amount
		var details Details
		sheet := xlFile.Sheets[0]
		sheet1 := xlFile.Sheets[1]
		for i, row := range sheet.Rows {
			if i > 0 {
				main.InvoiceNumber = common.InvoiceNumberType(row.Cells[0].String())
				main.InvoiceDate = common.DateType(row.Cells[1].String())
				main.InvoiceTime = common.TimeType(row.Cells[2].String())
				main.Seller.Identifier = common.BAN(row.Cells[3].String())
				main.Seller.Name = row.Cells[4].String()
				main.Seller.Address = row.Cells[5].String()
				main.Buyer.Identifier = common.BAN(row.Cells[6].String())
				main.Buyer.Name = row.Cells[7].String()
				main.CustomsClearanceMark = common.CustomsClearanceMarkEnum(row.Cells[8].String())
				main.InvoiceType = common.InvoiceTypeEnum(row.Cells[9].String())
				main.DonateMark = common.DonateMarkEnum(row.Cells[10].String())
				amount.SalesAmount, _ = row.Cells[11].Float()
				amount.TaxType = common.TaxTypeEnum(row.Cells[12].String())
				tmpvalue,_:=row.Cells[13].Float()
				amount.TaxRate = common.TaxRateEnum(tmpvalue)
				amount.TaxAmount, _ = row.Cells[14].Float()
				amount.TotalAmount, _ = row.Cells[15].Float()
				for index, row1 := range sheet1.Rows {
					if index > 0 && row1.Cells[0].String() == row1.Cells[0].String() {
						productItem := ProductItem{}
						productItem.Description = row1.Cells[1].String()
						productItem.Quantity, _ = row1.Cells[2].Float()
						productItem.UnitPrice, _ = row1.Cells[3].Float()
						productItem.Amount, _ = row1.Cells[4].Float()
						productItem.SequenceNumber = strconv.Itoa(index)
						details.ProductItem = append(details.ProductItem, productItem)
					}
				}
			}
		}
		invoice := Invoice{"", "", "", main, details, amount}
		errmsg += invoice.Main.Checked()
		errmsg += invoice.Details.Checked()
		errmsg += invoice.Amount.Checked()
		if errmsg == "" {
			errmsg = F0401ToXmls(invoice)
		}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

//========================================================
//整批上傳
func F0401ToXmls(invoice Invoice) string {
	Mig := "f0401"
	errmsg := ""
	if string(invoice.Main.InvoiceNumber) != "" {
		invoice.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		invoice.Head = "http://www.w3.org/2001/XMLSchema-instance"
		invoice.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(invoice); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			fsname := Mig + "-" + string(invoice.Main.InvoiceNumber) + ".xml"
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
			errmsg += turnkey.InvoiceInsert(Mig, string(invoice.Main.InvoiceNumber))
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}

func A0102S(date string) string {
	parmat := turnkey.SrarchMessage{"A0101", "", "", date, "G", "I"}
	var c = turnkey.TurnkeyMessage{}
	results := c.Views(parmat)
	errmsg := ""
	for _, row := range *results {
		errmsg += A0102(row)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func A0102(c turnkey.TurnkeyMessage) string {
	Mig := "A0102"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	fsname := Mig + "-" + c.InvoiceNumber + ".xml"
	invoiceConfirm := InvoiceConfirm{Head, Head1, Head2, common.InvoiceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveBan), common.BAN(c.SendBan), common.DateType(c.ReceiveDate), common.TimeType(c.ReceiveTime)}
	errmsg := invoiceConfirm.Checked()
	if errmsg == "" && string(invoiceConfirm.InvoiceNumber) != "" {
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(invoiceConfirm); err != nil {
			errmsg += err.Error()
		} else {
			tmp, _ := ioutil.ReadAll(w)
			migpath := common.Uppack(Mig)
			if migpath != "" {
				ioutil.WriteFile(migpath+fsname, tmp, 0644)
				errmsg += turnkey.InvoiceInsert(Mig, c.InvoiceNumber)
			} else {
				errmsg += "路徑不存在!!!!!"
			}
		}
	}
	return errmsg
}
