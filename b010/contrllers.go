package b010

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
//"TI003=開立日期 TI019=確認碼 TI014=發票編號 TI013='2'企業用戶
//賣方開給買方
//銷貨退回
func B0101S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "2"

	results := common.AllowanceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		errmsg += B0101(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func B0101(allowanceNumber string) string {
	Mig := "B0101"
	fsname := Mig + "-" + allowanceNumber + ".xml"
	var allowance = Allowance{}
	hj, errmsg := allowance.ViewSeller(allowanceNumber)
	if string(hj.Main.AllowanceNumber) != "" && errmsg == "" {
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
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}

//買方方開給賣方
//進貨退回
func B0101SellerS(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "2"

	results := common.BuyAllowanceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		errmsg += B0101Seller(tmp)
	}
	return errmsg
}
func B0101Seller(allowanceNumber string) string {
	Mig := "B0101"
	fsname := Mig + "-" + allowanceNumber + ".xml"
	var allowance = Allowance{}
	hj, errmsg := allowance.ViewBuyer(allowanceNumber)
	if string(hj.Main.AllowanceNumber) != "" && errmsg == "" {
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
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}
func B0102S(date string) {
	var c = turnkey.TurnkeyMessage{}
	parmat := turnkey.SrarchMessage{"B0101", "", "", date, "G", "I"}
	results := c.Views(parmat)
	for _, tmp := range *results {
		B0102(tmp)
	}
}
func B0102(c turnkey.TurnkeyMessage) string {
	Mig := "B0102"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	allowanceType := "2"
	if c.SendBan == common.SellerId {
		allowanceType := "1"
	}
	allowanceConfirm := AllowanceConfirm{Head, Head1, Head2, common.AllowanceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveBan), common.BAN(c.SendBan), common.DateType(c.ReceiveDate), common.TimeType(c.ReceiveTime), common.AllowanceTypeEnum(allowanceType)}
	errmsg := allowanceConfirm.Checked()
	if string(allowanceConfirm.AllowanceNumber) != "" && errmsg == "" {
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(allowanceConfirm); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		fsname := Mig + "-" + c.InvoiceNumber + ".xml"
		migpath := common.Uppack(Mig)
		if migpath != "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}
