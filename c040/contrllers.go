package c040

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"fmt"
	"io/ioutil"
	"strings"
)

//整批上傳===============================================================
func C0401S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "1"
	results := common.InvoiceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		errmsg += C0401(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func C0401(invoiceid string) string {
	var invoice = Invoice{}
	hj, errmsg := invoice.View(invoiceid)
	if string(hj.Main.InvoiceNumber) != "" && errmsg == "" {
		errmsg = C0401ToXmls(hj)
	}
	return errmsg
}

//Erp匯入
func C0401Erp(invoiceid string) string {
	var invoice = Invoice{}
	tmp, errmsg := invoice.View(invoiceid)
	if errmsg == "" {
		errmsg = C0401ToXmls(*tmp)
	}
	return errmsg
}

//xlsx匯入
func C0401InvoiceXlsx(excelFileName string) string {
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
				main.CarrierType = common.CarrierTypeEnum(row.Cells[11].String())
				main.CarrierId1 = row.Cells[12].String()
				main.CarrierId2 = row.Cells[13].String()
				main.PrintMark = row.Cells[14].String()
				main.NPOBAN = row.Cells[15].String()
				main.RandomNumber = row.Cells[16].String()
				amount.SalesAmount, _ = row.Cells[17].Float()
				amount.FreeTaxSalesAmount, _ = row.Cells[18].Float()
				amount.ZeroTaxSalesAmount, _ = row.Cells[19].Float()
				amount.TaxType = common.TaxTypeEnum(row.Cells[20].String())
				amount.TaxRate, _ = row.Cells[21].Float()
				amount.TaxAmount, _ = row.Cells[22].Float()
				amount.TotalAmount, _ = row.Cells[23].Float()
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
		errmsg += invoice.Details.Checked(string(invoice.Main.InvoiceNumber))
		errmsg += invoice.Amount.Checked()
		if errmsg == "" {
			errmsg = A0401ToXmls(invoice)
		}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func C0401ToXmls(invoice Invoice) string {
	Mig := "C0401"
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

/*
func C0401STest() string {
	errmsg := ""
	noset := common.TestInvoiceLists()

	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "2"

	results := common.InvoiceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for index, tmp := range aresults {
		errmsg += C0401Test(tmp, noset[index])
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func C0401Test(invoiceid, replaceno string) string {
	Mig := "C0401"
	var invoice = Invoice{}
	hj, errmsg := invoice.View(invoiceid, replaceno)
	if string(hj.Main.InvoiceNumber) != "" && errmsg == "" {
		hj.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		hj.Head = "http://www.w3.org/2001/XMLSchema-instance"
		hj.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(hj); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			fsname := Mig + "-" + replaceno + ".xml"
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
			errmsg += turnkey.InvoiceInsert(Mig, replaceno)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}
*/
