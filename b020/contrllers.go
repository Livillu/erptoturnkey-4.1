package b020

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"fmt"
	"io/ioutil"
	//"strconv"
	"strings"
)

//買方將賣方所開折讓單(B0101)作廢
func B0201S(date string) string {
	//1.LIST 要作廢的賣方所開折讓單作廢 RETURN allowanceNumber list
	//2.檢查已接收折讓單是否已上傳
	//3.將已上傳接收折讓單(B0102)的賣方所開折讓單作廢(B0101)已被買方確認(B0102)
	/*var searchparma = turnkey.Searchparma{"B0102", "c", "O", allowanceNumber, date, ""}
	isExit := turnkey.GetTurnkeyValu(searchparma)
	if isExit == nil || isExit.InvoiceNumber == "" {
		errmsg += "發票:" + tmp + "尚未上傳完成...\n"
	} else {
		errmsg += B0501(tmp)
	}*/
	errmsg := ""
	invoiceSearch := common.InvoiceSearch{date, "V", "2"}
	results := common.BuyAllowanceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"B0101", tmp, "", "", "", ""}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票[" + tmp + "]:尚未上傳完成...\n"
		} else {
			errmsg += B0201(tmp)
		}*/
		errmsg += B0201(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func B0201(invoicNumber string) string {
	Mig := "B0201"
	errmsg := ""
	var cancelAllowance = CancelAllowance{}
	ci := *cancelAllowance.ViewA(invoicNumber)
	if ci.CancelAllowanceNumber != "" {
		errmsg = ci.Checked()
		if errmsg == "" {
			ci.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
			ci.Head = "http://www.w3.org/2001/XMLSchema-instance"
			ci.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
			w := &bytes.Buffer{}
			w.Write(common.Msg)
			enc := xml.NewEncoder(w)
			enc.Indent("", "  ")
			if err := enc.Encode(ci); err != nil {
				panic(err)
			}
			tmp, _ := ioutil.ReadAll(w)
			fsname := Mig + "-" + invoicNumber + ".xml"
			migpath := common.Uppack(Mig)
			if migpath != "" {
				ioutil.WriteFile(migpath+fsname, tmp, 0644)
			} else {
				errmsg += "路徑不存在!!!!!"
			}
		}
	} else {
		errmsg = "查無資料!!!!\n"
	}
	return errmsg
}

func B0202S(date string) string {
	errmsg := ""
	var param = turnkey.SrarchMessage{"B0201", "", "", date, "G", "I"}
	var data = turnkey.TurnkeyMessage{}
	results := data.Views(param)
	for _, tmp := range *results {
		errmsg = B0202(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func B0202(c turnkey.TurnkeyMessage) string {
	Mig := "B0202"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	cancelAllowanceConfirm := CancelAllowanceConfirm{Head, Head1, Head2, common.AllowanceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveDate), common.BAN(c.SendBan), common.DateType(c.ReceiveDate), common.TimeType(c.ReceiveTime)}
	errmsg := cancelAllowanceConfirm.Checked()
	if errmsg == "" {
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(cancelAllowanceConfirm); err != nil {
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
