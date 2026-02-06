package a020

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"fmt"
	"io/ioutil"
	"strings"
)

//整批上傳
func A0201S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{date, "V", "2"}
	results := common.InvoiceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"A0101", tmp, "", "", "C", "O"}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票:" + tmp + "尚未上傳完成...\n"
		} else {
			errmsg += A0201(tmp)
		}*/
		errmsg += A0201(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func A0201(invoiceid string) string {
	Mig := "A0201"
	fsname := Mig + "-" + invoiceid + ".xml"
	var cancelInvoice = CancelInvoice{}
	hj, errmsg := cancelInvoice.View(invoiceid) //包含CHECKED
	if errmsg == "" && string(hj.CancelInvoiceNumber) != "" {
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
func A0202S(date string) string {
	errmsg := ""
	//parmat := turnkey.SrarchMessage{"A0201", "", "", date, "G", "I"}
	var c = turnkey.TurnkeyMessage{}
	results := c.A0202s(date)
	//fmt.Println(results)
	for _, tmp := range *results {
		errmsg += A0202(tmp)
		//是否自動更新ERP
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func A0202(c turnkey.TurnkeyMessage) string {
	Mig := "A0202"
	fsname := Mig + "-" + c.InvoiceNumber + ".xml"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	ReceiveDate, ReceiveTime := common.GetCurrentTime()
	cancelInvoiceConfirm := CancelInvoiceConfirm{Head, Head1, Head2, common.InvoiceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveBan), common.BAN(c.SendBan), ReceiveDate, ReceiveTime}
	errmsg := cancelInvoiceConfirm.Checked()
	if string(cancelInvoiceConfirm.CancelInvoiceNumber) != "" && errmsg == "" {
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(cancelInvoiceConfirm); err != nil {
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
