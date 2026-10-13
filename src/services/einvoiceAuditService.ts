import { save } from "@tauri-apps/plugin-dialog";
import { writeTextFile } from "@tauri-apps/plugin-fs";
import {
  EInvoiceAuditStatus,
  EInvoiceBooksRecord,
  EInvoiceFilterConfig,
  EInvoicePortalRecord,
  EInvoiceReconItem,
  EInvoiceSummaryMetrics,
} from "../types/einvoiceAuditTypes";
import { InvoiceSummary } from "../types/bindings/InvoiceSummary";

export class EInvoiceAuditService {
  /**
   * Normalize document / invoice number for resilient cross-system matching
   */
  static normalizeInvoiceNo(invNo: string | null | undefined): string {
    if (!invNo) return "";
    return invNo
      .toString()
      .trim()
      .toUpperCase()
      .replace(/[\s\-_/.]/g, "");
  }

  /**
   * Validate official 64-character hexadecimal SHA-256 IRN hash
   */
  static isValidIrn(irn: string | null | undefined): boolean {
    if (!irn) return false;
    const clean = irn.trim();
    return /^[a-fA-F0-9]{64}$/.test(clean);
  }

  /**
   * Parse CSV lines into array of string arrays handling quoted values
   */
  static parseCsvRows(csvText: string): string[][] {
    const rows: string[][] = [];
    let currentRow: string[] = [];
    let currentField = "";
    let insideQuotes = false;

    for (let i = 0; i < csvText.length; i++) {
      const char = csvText[i];
      const nextChar = csvText[i + 1];

      if (char === '"') {
        if (insideQuotes && nextChar === '"') {
          currentField += '"';
          i++; // Skip escaped quote
        } else {
          insideQuotes = !insideQuotes;
        }
      } else if (char === "," && !insideQuotes) {
        currentRow.push(currentField.trim());
        currentField = "";
      } else if ((char === "\r" || char === "\n") && !insideQuotes) {
        if (char === "\r" && nextChar === "\n") i++;
        currentRow.push(currentField.trim());
        if (currentRow.some((cell) => cell.length > 0)) {
          rows.push(currentRow);
        }
        currentRow = [];
        currentField = "";
      } else {
        currentField += char;
      }
    }

    if (currentField.length > 0 || currentRow.length > 0) {
      currentRow.push(currentField.trim());
      if (currentRow.some((cell) => cell.length > 0)) {
        rows.push(currentRow);
      }
    }

    return rows;
  }

  /**
   * Parse official NIC E-Invoice JSON (Bulk Generation or IRP Download)
   */
  static parseEInvoiceJson(jsonText: string): EInvoicePortalRecord[] {
    try {
      const data = typeof jsonText === "string" ? JSON.parse(jsonText) : jsonText;
      const records: EInvoicePortalRecord[] = [];

      const processDoc = (doc: any) => {
        if (!doc) return;

        // Extract Document Number & Date
        const docDtls = doc.DocDtls || doc.doc_dtls || doc;
        const invNo = (
          docDtls.No ||
          docDtls.no ||
          doc.DocNo ||
          doc.doc_no ||
          doc.invoice_number ||
          doc.inum ||
          ""
        ).toString().trim();
        if (!invNo) return;

        const invDate = (
          docDtls.Dt ||
          docDtls.dt ||
          doc.DocDate ||
          doc.doc_date ||
          doc.invoice_date ||
          ""
        ).toString().trim();
        const docTyp = (
          docDtls.Typ ||
          docDtls.typ ||
          doc.DocType ||
          doc.doc_type ||
          "INV"
        ).toString().toUpperCase();

        // Extract IRN & Ack Details
        const irn = (
          doc.Irn ||
          doc.irn ||
          doc.IRN ||
          doc.IrnNo ||
          ""
        ).toString().trim();
        const ackNo = (doc.AckNo || doc.ack_no || doc.ackNo || "").toString().trim();
        const ackDt = (doc.AckDt || doc.ack_date || doc.ackDt || "").toString().trim();

        // Extract Buyer Details
        const buyer = doc.BuyerDtls || doc.buyer_dtls || doc.buyer || {};
        const custGstin = (buyer.Gstin || buyer.gstin || buyer.ctin || "").toString().trim();
        const custName = (
          buyer.LglNm ||
          buyer.lgl_nm ||
          buyer.trade_name ||
          buyer.name ||
          ""
        ).toString().trim();
        const pos = (buyer.Pos || buyer.pos || "").toString().trim();

        // Extract Values
        const valDtls = doc.ValDtls || doc.val_dtls || doc.val || {};
        let txval = Number(valDtls.AssVal || valDtls.ass_val || doc.taxable_value || 0);
        let igst = Number(valDtls.IgstVal || valDtls.igst_val || doc.igst || 0);
        let cgst = Number(valDtls.CgstVal || valDtls.cgst_val || doc.cgst || 0);
        let sgst = Number(valDtls.SgstVal || valDtls.sgst_val || doc.sgst || 0);
        let cess = Number(valDtls.CesVal || valDtls.ces_val || doc.cess || 0);
        let totVal = Number(valDtls.TotInvVal || valDtls.tot_inv_val || doc.total_value || 0);

        // Line items accumulation if ValDtls is zero
        if (Array.isArray(doc.ItemList || doc.item_list || doc.items)) {
          const items = doc.ItemList || doc.item_list || doc.items;
          let itemsTx = 0;
          let itemsIgst = 0;
          let itemsCgst = 0;
          let itemsSgst = 0;
          let itemsCess = 0;
          let itemsTot = 0;

          for (const itm of items) {
            itemsTx += Number(itm.AssAmt || itm.ass_amt || itm.txval || 0);
            itemsIgst += Number(itm.IgstAmt || itm.igst_amt || itm.iamt || 0);
            itemsCgst += Number(itm.CgstAmt || itm.cgst_amt || itm.camt || 0);
            itemsSgst += Number(itm.SgstAmt || itm.sgst_amt || itm.samt || 0);
            itemsCess += Number(itm.CesAmt || itm.ces_amt || itm.csamt || 0);
            itemsTot += Number(itm.TotItemVal || itm.tot_item_val || 0);
          }

          if (txval === 0 && itemsTx > 0) txval = itemsTx;
          if (igst === 0 && itemsIgst > 0) igst = itemsIgst;
          if (cgst === 0 && itemsCgst > 0) cgst = itemsCgst;
          if (sgst === 0 && itemsSgst > 0) sgst = itemsSgst;
          if (cess === 0 && itemsCess > 0) cess = itemsCess;
          if (totVal === 0 && itemsTot > 0) totVal = itemsTot;
        }

        const totalTax = igst + cgst + sgst + cess;
        if (totVal === 0) totVal = txval + totalTax;

        // Status & Cancellation
        const rawStatus = (doc.Status || doc.status || "ACT").toString().toUpperCase();
        const isCancelled =
          rawStatus === "CNL" ||
          rawStatus === "CANCELLED" ||
          Boolean(doc.CancelDate || doc.cancel_date);
        const cancelDate = (doc.CancelDate || doc.cancel_date || "").toString().trim();

        records.push({
          invoice_number: invNo,
          invoice_date: invDate,
          document_type: docTyp,
          irn,
          ack_no: ackNo || undefined,
          ack_date: ackDt || undefined,
          customer_gstin: custGstin || undefined,
          customer_name: custName || undefined,
          place_of_supply: pos || undefined,
          taxable_value: Math.round(txval * 100) / 100,
          cgst_value: Math.round(cgst * 100) / 100,
          sgst_value: Math.round(sgst * 100) / 100,
          igst_value: Math.round(igst * 100) / 100,
          cess_value: Math.round(cess * 100) / 100,
          total_tax: Math.round(totalTax * 100) / 100,
          total_value: Math.round(totVal * 100) / 100,
          status: isCancelled ? "CNL" : "ACT",
          cancel_date: cancelDate || undefined,
          is_cancelled: isCancelled,
        });
      };

      if (Array.isArray(data)) {
        for (const item of data) processDoc(item);
      } else if (data.invoices && Array.isArray(data.invoices)) {
        for (const item of data.invoices) processDoc(item);
      } else if (data.data && Array.isArray(data.data)) {
        for (const item of data.data) processDoc(item);
      } else {
        processDoc(data);
      }

      return records;
    } catch (err) {
      console.error("Failed to parse E-Invoice JSON:", err);
      throw new Error(`Invalid E-Invoice JSON: ${err instanceof Error ? err.message : String(err)}`);
    }
  }

  /**
   * Parse E-Invoice Portal CSV / Excel export
   */
  static parseEInvoiceCsv(csvText: string): EInvoicePortalRecord[] {
    const rows = this.parseCsvRows(csvText);
    if (rows.length < 2) return [];

    let headerIdx = -1;
    for (let r = 0; r < Math.min(10, rows.length); r++) {
      const line = rows[r].map((c) => c.toLowerCase()).join(" ");
      if (line.includes("irn") || line.includes("doc no") || line.includes("invoice no") || line.includes("ack")) {
        headerIdx = r;
        break;
      }
    }

    if (headerIdx === -1) headerIdx = 0;
    const headers = rows[headerIdx].map((h) => h.toLowerCase().trim());

    const colIdx = {
      irn: headers.findIndex((h) => h.includes("irn") || h.includes("hash")),
      ackNo: headers.findIndex((h) => h.includes("ack no") || h.includes("ack_no") || h.includes("acknowledgement no")),
      ackDate: headers.findIndex((h) => h.includes("ack date") || h.includes("ack_dt")),
      docNo: headers.findIndex(
        (h) =>
          h.includes("doc no") ||
          h.includes("invoice no") ||
          h.includes("inv no") ||
          h.includes("bill no") ||
          h === "inum"
      ),
      docDate: headers.findIndex((h) => h.includes("doc date") || h.includes("invoice date") || h.includes("inv dt") || h === "date"),
      docType: headers.findIndex((h) => h.includes("doc typ") || h.includes("type")),
      gstin: headers.findIndex((h) => h.includes("buyer gstin") || h.includes("recipient gstin") || h.includes("gstin")),
      name: headers.findIndex((h) => h.includes("buyer legal name") || h.includes("buyer name") || h.includes("party name") || h.includes("name")),
      pos: headers.findIndex((h) => h.includes("pos") || h.includes("place of supply")),
      taxable: headers.findIndex((h) => h.includes("taxable value") || h.includes("assessable") || h.includes("taxable")),
      igst: headers.findIndex((h) => h.includes("igst")),
      cgst: headers.findIndex((h) => h.includes("cgst")),
      sgst: headers.findIndex((h) => h.includes("sgst")),
      cess: headers.findIndex((h) => h.includes("cess")),
      totalVal: headers.findIndex((h) => h.includes("total invoice") || h.includes("total val") || h.includes("gross")),
      status: headers.findIndex((h) => h.includes("status") || h.includes("active/cancel")),
      cancelDate: headers.findIndex((h) => h.includes("cancel date") || h.includes("cnl dt")),
    };

    const aggregated = new Map<string, EInvoicePortalRecord>();

    for (let r = headerIdx + 1; r < rows.length; r++) {
      const row = rows[r];
      if (!row || row.length === 0) continue;

      const rawDocNo = colIdx.docNo >= 0 ? row[colIdx.docNo] : "";
      if (!rawDocNo) continue;

      const norm = this.normalizeInvoiceNo(rawDocNo);
      if (!norm) continue;

      const parseNum = (idx: number) => {
        if (idx < 0 || idx >= row.length) return 0;
        const v = parseFloat(row[idx].replace(/[^0-9.-]/g, ""));
        return isNaN(v) ? 0 : v;
      };

      const irn = colIdx.irn >= 0 ? row[colIdx.irn] : "";
      const ackNo = colIdx.ackNo >= 0 ? row[colIdx.ackNo] : "";
      const ackDate = colIdx.ackDate >= 0 ? row[colIdx.ackDate] : "";
      const docDate = colIdx.docDate >= 0 ? row[colIdx.docDate] : "";
      const docType = (colIdx.docType >= 0 ? row[colIdx.docType] : "INV").toUpperCase();
      const gstin = colIdx.gstin >= 0 ? row[colIdx.gstin] : "";
      const name = colIdx.name >= 0 ? row[colIdx.name] : "";
      const pos = colIdx.pos >= 0 ? row[colIdx.pos] : "";

      const txval = parseNum(colIdx.taxable);
      const igst = parseNum(colIdx.igst);
      const cgst = parseNum(colIdx.cgst);
      const sgst = parseNum(colIdx.sgst);
      const cess = parseNum(colIdx.cess);
      const totalVal = parseNum(colIdx.totalVal);

      const rawStatus = (colIdx.status >= 0 ? row[colIdx.status] : "ACT").toUpperCase();
      const isCancelled = rawStatus.includes("CNL") || rawStatus.includes("CANCEL");
      const cancelDate = colIdx.cancelDate >= 0 ? row[colIdx.cancelDate] : "";

      if (aggregated.has(norm)) {
        // Multi-line aggregation
        const existing = aggregated.get(norm)!;
        existing.taxable_value = Math.round((existing.taxable_value + txval) * 100) / 100;
        existing.igst_value = Math.round((existing.igst_value + igst) * 100) / 100;
        existing.cgst_value = Math.round((existing.cgst_value + cgst) * 100) / 100;
        existing.sgst_value = Math.round((existing.sgst_value + sgst) * 100) / 100;
        existing.cess_value = Math.round((existing.cess_value + cess) * 100) / 100;
        existing.total_tax =
          Math.round((existing.igst_value + existing.cgst_value + existing.sgst_value + existing.cess_value) * 100) /
          100;
        if (totalVal > existing.total_value) existing.total_value = totalVal;
        if (!existing.irn && irn) existing.irn = irn;
      } else {
        const totalTax = igst + cgst + sgst + cess;
        aggregated.set(norm, {
          invoice_number: rawDocNo,
          invoice_date: docDate,
          document_type: docType,
          irn,
          ack_no: ackNo || undefined,
          ack_date: ackDate || undefined,
          customer_gstin: gstin,
          customer_name: name,
          place_of_supply: pos,
          taxable_value: Math.round(txval * 100) / 100,
          igst_value: Math.round(igst * 100) / 100,
          cgst_value: Math.round(cgst * 100) / 100,
          sgst_value: Math.round(sgst * 100) / 100,
          cess_value: Math.round(cess * 100) / 100,
          total_tax: Math.round(totalTax * 100) / 100,
          total_value: Math.round((totalVal || (txval + totalTax)) * 100) / 100,
          status: isCancelled ? "CNL" : "ACT",
          cancel_date: cancelDate || undefined,
          is_cancelled: isCancelled,
        });
      }
    }

    return Array.from(aggregated.values());
  }

  /**
   * Convert existing system InvoiceSummary records into EInvoiceBooksRecord
   */
  static convertInvoiceSummariesToBooksRecords(summaries: InvoiceSummary[]): EInvoiceBooksRecord[] {
    return summaries.map((inv) => ({
      invoice_number: inv.invoice_number,
      invoice_date: inv.invoice_date,
      customer_code: inv.customer_code,
      customer_name: inv.customer_name,
      taxable_value: Math.round((inv.total_taxable || 0) * 100) / 100,
      total_tax: Math.round((inv.total_tax || 0) * 100) / 100,
      total_value: Math.round((inv.total_value || 0) * 100) / 100,
      igst_value: 0,
      cgst_value: Math.round(((inv.total_tax || 0) / 2) * 100) / 100,
      sgst_value: Math.round(((inv.total_tax || 0) / 2) * 100) / 100,
      cess_value: 0,
      status: inv.status || "Active",
      invoice_type: "INV",
    }));
  }

  /**
   * Core E-Invoice Reconciliation Engine
   * Compares Books vs IRP Portal, checks IRN authenticity, statuses, and variances
   */
  static reconcile(
    books: EInvoiceBooksRecord[],
    einvoices: EInvoicePortalRecord[],
    tolerance: number = 1.0
  ): { items: EInvoiceReconItem[]; metrics: EInvoiceSummaryMetrics } {
    const booksMap = new Map<string, EInvoiceBooksRecord>();
    const irpMap = new Map<string, EInvoicePortalRecord>();
    const duplicateBooksKeys = new Set<string>();
    const duplicateIrpKeys = new Set<string>();

    for (const b of books) {
      const norm = this.normalizeInvoiceNo(b.invoice_number);
      if (!norm) continue;
      if (booksMap.has(norm)) {
        duplicateBooksKeys.add(norm);
      } else {
        booksMap.set(norm, b);
      }
    }

    for (const e of einvoices) {
      const norm = this.normalizeInvoiceNo(e.invoice_number);
      if (!norm) continue;
      if (irpMap.has(norm)) {
        duplicateIrpKeys.add(norm);
      } else {
        irpMap.set(norm, e);
      }
    }

    const allKeys = new Set([...Array.from(booksMap.keys()), ...Array.from(irpMap.keys())]);
    const items: EInvoiceReconItem[] = [];

    let matchedCount = 0;
    let irnMissingInBooksCount = 0;
    let pendingIrnGenerationCount = 0;
    let irpOnlyCount = 0;
    let cancelledMismatchCount = 0;
    let valueMismatchCount = 0;
    let gstMismatchCount = 0;
    let duplicateCount = duplicateBooksKeys.size + duplicateIrpKeys.size;

    let booksTotalTaxable = 0;
    let booksTotalTax = 0;
    let booksTotalValue = 0;

    let irpTotalTaxable = 0;
    let irpTotalTax = 0;
    let irpTotalValue = 0;

    let unregisteredIrnTurnover = 0;
    let unregisteredIrnTax = 0;
    let cancelledIrnRiskTax = 0;

    for (const key of Array.from(allKeys)) {
      const b = booksMap.get(key);
      const e = irpMap.get(key);

      if (b) {
        booksTotalTaxable += b.taxable_value;
        booksTotalTax += b.total_tax;
        booksTotalValue += b.total_value;
      }

      if (e) {
        irpTotalTaxable += e.taxable_value;
        irpTotalTax += e.total_tax;
        irpTotalValue += e.total_value;
      }

      const isDuplicate = duplicateBooksKeys.has(key) || duplicateIrpKeys.has(key);
      const isCancelledInBooks = b ? (b.status === "Cancelled" || b.status === "Deleted") : false;
      const isCancelledInIrp = e ? Boolean(e.is_cancelled || e.status === "CNL") : false;

      // Variances (Books - IRP)
      const bTaxable = b ? b.taxable_value : 0;
      const eTaxable = e ? e.taxable_value : 0;
      const diffTaxable = Math.round((bTaxable - eTaxable) * 100) / 100;

      const bCgst = b ? b.cgst_value : 0;
      const eCgst = e ? e.cgst_value : 0;
      const diffCgst = Math.round((bCgst - eCgst) * 100) / 100;

      const bSgst = b ? b.sgst_value : 0;
      const eSgst = e ? e.sgst_value : 0;
      const diffSgst = Math.round((bSgst - eSgst) * 100) / 100;

      const bIgst = b ? b.igst_value : 0;
      const eIgst = e ? e.igst_value : 0;
      const diffIgst = Math.round((bIgst - eIgst) * 100) / 100;

      const bCess = b ? b.cess_value : 0;
      const eCess = e ? e.cess_value : 0;
      const diffCess = Math.round((bCess - eCess) * 100) / 100;

      const bTax = b ? b.total_tax : 0;
      const eTax = e ? e.total_tax : 0;
      const diffTax = Math.round((bTax - eTax) * 100) / 100;

      const bTotal = b ? b.total_value : 0;
      const eTotal = e ? e.total_value : 0;
      const diffTotal = Math.round((bTotal - eTotal) * 100) / 100;

      const activeIrn = e?.irn || b?.irn || "";
      const isIrnValid = this.isValidIrn(activeIrn);

      let status: EInvoiceAuditStatus = "MATCHED";
      let statusLabel = "Matched (IRN Valid)";
      let statusSeverity: EInvoiceReconItem["status_severity"] = "success";
      let diagnosis = "";
      let action = "";
      let isWithinTolerance = false;
      let hasRateMismatch = false;
      let irnSyncNeeded = false;

      if (isDuplicate) {
        status = "DUPLICATE_IRN";
        statusLabel = "Duplicate Document Ref";
        statusSeverity = "error";
        diagnosis = `Duplicate invoice reference found for document '${key}' across uploaded batch or registers.`;
        action = "Eliminate duplicate entry in ERP sales register or portal file before statutory reporting.";
      } else if (!e && b) {
        // Only in books - E-Invoice not generated
        status = "PENDING_IRN_GENERATION";
        statusLabel = "IRN Not Generated (Books Only)";
        statusSeverity = "error";
        pendingIrnGenerationCount++;
        unregisteredIrnTurnover += b.taxable_value;
        unregisteredIrnTax += b.total_tax;
        diagnosis = `Invoice is recorded in internal ERP (Turnover: ₹${b.taxable_value.toFixed(
          2
        )}), but no E-Invoice / IRN exists on the IRP portal. Under GST Rule 48(4), invoices without IRN are legally invalid and recipient cannot claim ITC.`;
        action = "Generate IRN immediately on NIC IRP portal or push via GSP API before tax filing cut-off.";
      } else if (e && !b) {
        // Only in IRP
        status = "IRP_ONLY";
        statusLabel = "In IRP Only (Missing in Books)";
        statusSeverity = "purple";
        irpOnlyCount++;
        diagnosis = `E-Invoice exists on IRP portal (IRN: ${e.irn.substring(
          0,
          12
        )}..., Tax: ₹${e.total_tax.toFixed(2)}), but has no corresponding record in the ERP outward sales register.`;
        action = "Verify whether this sales entry was omitted in internal ERP or if an erroneous e-Invoice was generated.";
      } else if (isCancelledInBooks !== isCancelledInIrp) {
        // Cancelled Mismatch
        status = "CANCELLED_MISMATCH";
        statusLabel = "IRP / Books Cancellation Mismatch";
        statusSeverity = "error";
        cancelledMismatchCount++;
        cancelledIrnRiskTax += (b?.total_tax || 0) + (e?.total_tax || 0);

        if (isCancelledInBooks && !isCancelledInIrp) {
          diagnosis = `Invoice was voided/cancelled in internal ERP books, but remains active on the IRP portal. If past 24 hours, IRN cannot be cancelled on IRP and must be reversed via Credit Note in GSTR-1.`;
          action = "Issue a statutory GST Credit Note under Section 34 or cancel on portal if within 24 hours.";
        } else {
          diagnosis = `E-Invoice was cancelled on the IRP portal (Cancel Date: ${
            e?.cancel_date || "N/A"
          }), but remains Active in ERP sales register. Creates risk of unbacked trade debt.`;
          action = "Void/cancel the invoice in internal ERP or issue a fresh replacement invoice and IRN.";
        }
      } else {
        // Present in both systems
        const taxableAbsDiff = Math.abs(diffTaxable);
        const taxAbsDiff = Math.abs(diffTax);
        isWithinTolerance = taxableAbsDiff <= tolerance && taxAbsDiff <= tolerance;

        const hasHeadMismatch =
          (bIgst > 0 && eIgst === 0 && eCgst > 0) || (eIgst > 0 && bIgst === 0 && bCgst > 0);
        hasRateMismatch = Math.abs(diffTax) > tolerance && taxableAbsDiff <= tolerance;

        // Check if ERP books have the IRN saved
        const booksHasIrn = Boolean(b?.irn && this.isValidIrn(b.irn));
        const irpHasIrn = Boolean(e?.irn && this.isValidIrn(e.irn));

        if (irpHasIrn && !booksHasIrn) {
          irnSyncNeeded = true;
        }

        if (irpHasIrn && !booksHasIrn && isWithinTolerance && !hasHeadMismatch) {
          status = "IRN_MISSING_IN_BOOKS";
          statusLabel = "IRN Generated (Pending ERP Sync)";
          statusSeverity = "info";
          irnMissingInBooksCount++;
          diagnosis = `E-Invoice was successfully registered on IRP (Ack No: ${
            e?.ack_no || "N/A"
          }), but 64-char IRN is not yet written back to your ERP database.`;
          action = "Sync IRN & Ack details back to your ERP database to enable QR code printing on customer tax invoices.";
        } else if (isWithinTolerance && !hasHeadMismatch) {
          status = "MATCHED";
          statusLabel = "Matched (Reconciled)";
          statusSeverity = "success";
          matchedCount++;
          diagnosis =
            taxableAbsDiff === 0 && taxAbsDiff === 0
              ? `Fully reconciled. Valid IRN attached (${e?.irn?.substring(0, 16)}...) and zero value variance.`
              : `Matched within allowed tolerance of ±₹${tolerance.toFixed(2)} (Taxable diff: ₹${diffTaxable.toFixed(
                  2
                )}, Tax diff: ₹${diffTax.toFixed(2)}).`;
          action = "No statutory action required. E-Invoice audit passed.";
        } else if (taxableAbsDiff > tolerance) {
          status = "VALUE_MISMATCH";
          statusLabel = "Taxable Turnover Mismatch";
          statusSeverity = "warning";
          valueMismatchCount++;
          diagnosis = `Assessable turnover discrepancy of ₹${diffTaxable.toFixed(
            2
          )} (Books: ₹${bTaxable.toFixed(2)}, IRP: ₹${eTaxable.toFixed(2)}).`;
          action = "Inspect invoice line discounts or quantities. An E-Invoice once registered cannot be edited; issue a Credit/Debit Note.";
        } else {
          status = "GST_MISMATCH";
          statusLabel = "GST Tax Head / Rate Mismatch";
          statusSeverity = "warning";
          gstMismatchCount++;
          if (hasHeadMismatch) {
            diagnosis = `Tax classification conflict: Books has ${
              bIgst > 0 ? "Interstate IGST" : "Intrastate CGST+SGST"
            }, but IRP has ${eIgst > 0 ? "Interstate IGST" : "Intrastate CGST+SGST"}.`;
            action = "Verify customer place of supply (POS) and issue corrective credit note & fresh invoice.";
          } else {
            diagnosis = `Tax value variance of ₹${diffTax.toFixed(
              2
            )} despite matching assessable turnover. Possible GST slab discrepancy.`;
            action = "Verify HSN tax percentage applied in ERP versus IRP payload.";
          }
        }
      }

      items.push({
        key,
        normalized_invoice_number: key,
        status,
        status_label: statusLabel,
        status_severity: statusSeverity,
        books: b,
        einvoice: e,
        diff_taxable: diffTaxable,
        diff_cgst: diffCgst,
        diff_sgst: diffSgst,
        diff_igst: diffIgst,
        diff_cess: diffCess,
        diff_tax: diffTax,
        diff_total: diffTotal,
        is_irn_valid: isIrnValid,
        is_cancelled_in_books: isCancelledInBooks,
        is_cancelled_in_irp: isCancelledInIrp,
        has_rate_mismatch: hasRateMismatch,
        is_within_tolerance: isWithinTolerance,
        irn_sync_needed: irnSyncNeeded,
        audit_diagnosis: diagnosis,
        recommended_action: action,
      });
    }

    // Sort order: High risk first (Cancelled, Pending IRN, Mismatches), then Sync, then Matched
    const severityOrder: Record<EInvoiceAuditStatus, number> = {
      CANCELLED_MISMATCH: 1,
      PENDING_IRN_GENERATION: 2,
      DUPLICATE_IRN: 3,
      VALUE_MISMATCH: 4,
      GST_MISMATCH: 5,
      IRP_ONLY: 6,
      IRN_MISSING_IN_BOOKS: 7,
      MATCHED: 8,
    };

    items.sort((a, b) => {
      const orderA = severityOrder[a.status] || 99;
      const orderB = severityOrder[b.status] || 99;
      if (orderA !== orderB) return orderA - orderB;
      return a.normalized_invoice_number.localeCompare(b.normalized_invoice_number);
    });

    const totalRecords = items.length;
    const matchedPercent =
      totalRecords > 0 ? Math.round(((matchedCount + irnMissingInBooksCount) / totalRecords) * 1000) / 10 : 0;
    const netDiffTaxable = Math.round((booksTotalTaxable - irpTotalTaxable) * 100) / 100;
    const netDiffTax = Math.round((booksTotalTax - irpTotalTax) * 100) / 100;
    const netDiffTotal = Math.round((booksTotalValue - irpTotalValue) * 100) / 100;

    const metrics: EInvoiceSummaryMetrics = {
      total_records: totalRecords,
      matched_count: matchedCount,
      matched_percent: matchedPercent,
      irn_missing_in_books_count: irnMissingInBooksCount,
      pending_irn_generation_count: pendingIrnGenerationCount,
      irp_only_count: irpOnlyCount,
      cancelled_mismatch_count: cancelledMismatchCount,
      value_mismatch_count: valueMismatchCount,
      gst_mismatch_count: gstMismatchCount,
      duplicate_count: duplicateCount,
      books_total_taxable: Math.round(booksTotalTaxable * 100) / 100,
      books_total_tax: Math.round(booksTotalTax * 100) / 100,
      books_total_value: Math.round(booksTotalValue * 100) / 100,
      irp_total_taxable: Math.round(irpTotalTaxable * 100) / 100,
      irp_total_tax: Math.round(irpTotalTax * 100) / 100,
      irp_total_value: Math.round(irpTotalValue * 100) / 100,
      net_diff_taxable: netDiffTaxable,
      net_diff_tax: netDiffTax,
      net_diff_total: netDiffTotal,
      unregistered_irn_turnover: Math.round(unregisteredIrnTurnover * 100) / 100,
      unregistered_irn_tax: Math.round(unregisteredIrnTax * 100) / 100,
      cancelled_irn_risk_tax: Math.round(cancelledIrnRiskTax * 100) / 100,
    };

    return { items, metrics };
  }

  /**
   * Filter items based on active configuration
   */
  static filterItems(items: EInvoiceReconItem[], config: EInvoiceFilterConfig): EInvoiceReconItem[] {
    return items.filter((item) => {
      if (config.selected_status !== "ALL" && item.status !== config.selected_status) {
        return false;
      }

      if (
        config.hide_tolerated_matches &&
        item.status === "MATCHED" &&
        item.is_within_tolerance &&
        (item.diff_taxable !== 0 || item.diff_tax !== 0)
      ) {
        return false;
      }

      const itemDate = item.books?.invoice_date || item.einvoice?.invoice_date || "";
      if (config.date_from && itemDate && itemDate < config.date_from) {
        return false;
      }
      if (config.date_to && itemDate && itemDate > config.date_to) {
        return false;
      }

      if (config.doc_type_filter && config.doc_type_filter !== "ALL") {
        const docType = item.einvoice?.document_type || item.books?.invoice_type || "INV";
        if (docType !== config.doc_type_filter) return false;
      }

      if (config.search_query && config.search_query.trim()) {
        const query = config.search_query.toLowerCase().trim();
        const invNo = (item.books?.invoice_number || item.einvoice?.invoice_number || "").toLowerCase();
        const custName = (item.books?.customer_name || item.einvoice?.customer_name || "").toLowerCase();
        const gstin = (item.books?.customer_gstin || item.einvoice?.customer_gstin || "").toLowerCase();
        const irn = (item.einvoice?.irn || item.books?.irn || "").toLowerCase();
        const diag = item.audit_diagnosis.toLowerCase();

        if (
          !invNo.includes(query) &&
          !custName.includes(query) &&
          !gstin.includes(query) &&
          !irn.includes(query) &&
          !diag.includes(query)
        ) {
          return false;
        }
      }

      return true;
    });
  }

  /**
   * Realistic E-Invoice Demonstration Dataset
   */
  static getSampleEInvoiceDataset(): {
    books: EInvoiceBooksRecord[];
    einvoices: EInvoicePortalRecord[];
  } {
    const books: EInvoiceBooksRecord[] = [
      {
        invoice_number: "INV-2025-101",
        invoice_date: "2025-05-02",
        customer_name: "Apex Precision Engineering Ltd",
        customer_gstin: "33AAACA1234F1Z1",
        customer_code: "CUST-001",
        taxable_value: 250000.0,
        cgst_value: 22500.0,
        sgst_value: 22500.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 45000.0,
        total_value: 295000.0,
        status: "Active",
        irn: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
      },
      {
        invoice_number: "INV-2025-102",
        invoice_date: "2025-05-04",
        customer_name: "Bharat Metal Works Pvt Ltd",
        customer_gstin: "29AABCB4567M1Z5",
        customer_code: "CUST-002",
        taxable_value: 140000.0,
        cgst_value: 0.0,
        sgst_value: 0.0,
        igst_value: 25200.0,
        cess_value: 0.0,
        total_tax: 25200.0,
        total_value: 165200.0,
        status: "Active",
        irn: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      },
      {
        invoice_number: "INV-2025-103",
        invoice_date: "2025-05-07",
        customer_name: "Dynamic Automotive Spares",
        customer_gstin: "33AABCD7890K1Z9",
        customer_code: "CUST-003",
        taxable_value: 88500.0,
        cgst_value: 7965.0,
        sgst_value: 7965.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 15930.0,
        total_value: 104430.0,
        status: "Active",
        // IRN missing in Books! (Generated on IRP)
      },
      {
        invoice_number: "INV-2025-104",
        invoice_date: "2025-05-10",
        customer_name: "Southern Hydraulic Systems",
        customer_gstin: "33AABCE1122D1Z2",
        customer_code: "CUST-004",
        taxable_value: 320000.0,
        cgst_value: 28800.0,
        sgst_value: 28800.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 57600.0,
        total_value: 377600.0,
        status: "Active",
        // Pending IRN generation in Books!
      },
      {
        invoice_number: "INV-2025-105",
        invoice_date: "2025-05-12",
        customer_name: "Titan Castings Limited",
        customer_gstin: "27AABCT9988P1Z8",
        customer_code: "CUST-005",
        taxable_value: 180000.0,
        cgst_value: 16200.0,
        sgst_value: 16200.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 32400.0,
        total_value: 212400.0,
        status: "Active",
      },
      {
        invoice_number: "INV-2025-106",
        invoice_date: "2025-05-15",
        customer_name: "Matrix Fasteners Inc",
        customer_gstin: "33AACCM5544B1Z3",
        customer_code: "CUST-006",
        taxable_value: 95000.0,
        cgst_value: 8550.0,
        sgst_value: 8550.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 17100.0,
        total_value: 112100.0,
        status: "Cancelled", // Voided in ERP books, but active on IRP!
      },
    ];

    const einvoices: EInvoicePortalRecord[] = [
      {
        invoice_number: "INV-2025-101",
        invoice_date: "2025-05-02",
        document_type: "INV",
        irn: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
        ack_no: "112510002341",
        ack_date: "2025-05-02 14:22:10",
        customer_gstin: "33AAACA1234F1Z1",
        customer_name: "Apex Precision Engineering Ltd",
        taxable_value: 250000.0,
        cgst_value: 22500.0,
        sgst_value: 22500.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 45000.0,
        total_value: 295000.0,
        status: "ACT",
      },
      {
        invoice_number: "INV-2025-102",
        invoice_date: "2025-05-04",
        document_type: "INV",
        irn: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
        ack_no: "112510002388",
        ack_date: "2025-05-04 11:05:44",
        customer_gstin: "29AABCB4567M1Z5",
        customer_name: "Bharat Metal Works Pvt Ltd",
        taxable_value: 140000.0,
        cgst_value: 0.0,
        sgst_value: 0.0,
        igst_value: 25200.0,
        cess_value: 0.0,
        total_tax: 25200.0,
        total_value: 165200.0,
        status: "ACT",
      },
      {
        invoice_number: "INV-2025-103",
        invoice_date: "2025-05-07",
        document_type: "INV",
        irn: "a591a6d40bf420404a011733cfb7b190d62c65bf0bcda32b57b277d9ad9f146e",
        ack_no: "112510002450",
        ack_date: "2025-05-07 16:40:12",
        customer_gstin: "33AABCD7890K1Z9",
        customer_name: "Dynamic Automotive Spares",
        taxable_value: 88500.0,
        cgst_value: 7965.0,
        sgst_value: 7965.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 15930.0,
        total_value: 104430.0,
        status: "ACT",
      },
      {
        invoice_number: "INV-2025-105",
        invoice_date: "2025-05-12",
        document_type: "INV",
        irn: "2c26b46b68ffc68ff99b453c1d30413413422d706483bfa0f98a5e886266e7ae",
        ack_no: "112510002511",
        ack_date: "2025-05-12 10:15:30",
        customer_gstin: "27AABCT9988P1Z8",
        customer_name: "Titan Castings Limited",
        // Value Mismatch (Portal has 170000 instead of 180000)
        taxable_value: 170000.0,
        cgst_value: 0.0,
        sgst_value: 0.0,
        igst_value: 30600.0,
        cess_value: 0.0,
        total_tax: 30600.0,
        total_value: 200600.0,
        status: "ACT",
      },
      {
        invoice_number: "INV-2025-106",
        invoice_date: "2025-05-15",
        document_type: "INV",
        irn: "fcde2b2edba56bf408601fb721fe9b5c338d10ee429ea04fae5511b68fbf8fb9",
        ack_no: "112510002602",
        ack_date: "2025-05-15 09:50:00",
        customer_gstin: "33AACCM5544B1Z3",
        customer_name: "Matrix Fasteners Inc",
        taxable_value: 95000.0,
        cgst_value: 8550.0,
        sgst_value: 8550.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 17100.0,
        total_value: 112100.0,
        status: "ACT", // Active on portal, cancelled in books!
      },
      {
        invoice_number: "INV-2025-108",
        invoice_date: "2025-05-20",
        document_type: "INV",
        irn: "d41d8cd98f00b204e9800998ecf8427e9f86d081884c7d659a2feaa0c55ad015",
        ack_no: "112510002770",
        ack_date: "2025-05-20 18:00:22",
        customer_gstin: "33AABCO4433R1Z7",
        customer_name: "Omni Industrial Automations",
        taxable_value: 120000.0,
        cgst_value: 10800.0,
        sgst_value: 10800.0,
        igst_value: 0.0,
        cess_value: 0.0,
        total_tax: 21600.0,
        total_value: 141600.0,
        status: "ACT", // In IRP Only
      },
    ];

    return { books, einvoices };
  }

  /**
   * Export comprehensive reconciliation workpaper to CSV
   */
  static async exportReconciliationCsv(
    items: EInvoiceReconItem[],
    metrics: EInvoiceSummaryMetrics,
    companyName: string = "Sales Monitoring System"
  ): Promise<boolean> {
    try {
      const lines: string[] = [];

      // Header Block
      lines.push(`"E-INVOICE (IRP) VS BOOKS OUTWARD SALES RECONCILIATION AUDIT REPORT"`);
      lines.push(`"Company Name: ${companyName}"`);
      lines.push(`"Audit Execution Date: ${new Date().toLocaleString()}"`);
      lines.push(`"E-Invoice Reconciliation Health Score: ${metrics.matched_percent}%"`);
      lines.push(`"Total Documents Examined: ${metrics.total_records}"`);
      lines.push(`"Matched With Valid IRN: ${metrics.matched_count}"`);
      lines.push(`"IRN Missing in Books (Sync Needed): ${metrics.irn_missing_in_books_count}"`);
      lines.push(`"Un-Generated E-Invoices (Rule 48(4) Risk): ${metrics.pending_irn_generation_count}"`);
      lines.push(`"IRP Portal Only (Missing in Books): ${metrics.irp_only_count}"`);
      lines.push(`"Cancelled / Voided Conflicts: ${metrics.cancelled_mismatch_count}"`);
      lines.push(`"Turnover / Tax Discrepancies: ${metrics.value_mismatch_count + metrics.gst_mismatch_count}"`);
      lines.push(`"Books Total Taxable (INR): ${metrics.books_total_taxable}"`);
      lines.push(`"IRP Total Taxable (INR): ${metrics.irp_total_taxable}"`);
      lines.push(`"Net Assessable Variance (INR): ${metrics.net_diff_taxable}"`);
      lines.push("");

      // Table Header
      const headers = [
        "Audit Status",
        "Invoice Number",
        "IRN (64-character hash)",
        "Ack Number",
        "Ack Date",
        "Invoice Date",
        "Customer Name",
        "Customer GSTIN",
        "Books Taxable (INR)",
        "IRP Taxable (INR)",
        "Diff Taxable (INR)",
        "Books CGST (INR)",
        "IRP CGST (INR)",
        "Books SGST (INR)",
        "IRP SGST (INR)",
        "Books IGST (INR)",
        "IRP IGST (INR)",
        "Books Total Tax (INR)",
        "IRP Total Tax (INR)",
        "Diff Total Tax (INR)",
        "Books Total Value (INR)",
        "IRP Total Value (INR)",
        "Diff Total Value (INR)",
        "IRP Status",
        "Books Status",
        "Audit Diagnosis & Findings",
        "Statutory Action under Rule 48(4)",
      ];
      lines.push(headers.map((h) => `"${h}"`).join(","));

      // Data Rows
      for (const itm of items) {
        const row = [
          itm.status_label,
          itm.books?.invoice_number || itm.einvoice?.invoice_number || "",
          itm.einvoice?.irn || itm.books?.irn || "",
          itm.einvoice?.ack_no || "",
          itm.einvoice?.ack_date || "",
          itm.books?.invoice_date || itm.einvoice?.invoice_date || "",
          itm.books?.customer_name || itm.einvoice?.customer_name || "",
          itm.books?.customer_gstin || itm.einvoice?.customer_gstin || "",
          itm.books?.taxable_value != null ? itm.books.taxable_value.toFixed(2) : "",
          itm.einvoice?.taxable_value != null ? itm.einvoice.taxable_value.toFixed(2) : "",
          itm.diff_taxable.toFixed(2),
          itm.books?.cgst_value != null ? itm.books.cgst_value.toFixed(2) : "",
          itm.einvoice?.cgst_value != null ? itm.einvoice.cgst_value.toFixed(2) : "",
          itm.books?.sgst_value != null ? itm.books.sgst_value.toFixed(2) : "",
          itm.einvoice?.sgst_value != null ? itm.einvoice.sgst_value.toFixed(2) : "",
          itm.books?.igst_value != null ? itm.books.igst_value.toFixed(2) : "",
          itm.einvoice?.igst_value != null ? itm.einvoice.igst_value.toFixed(2) : "",
          itm.books?.total_tax != null ? itm.books.total_tax.toFixed(2) : "",
          itm.einvoice?.total_tax != null ? itm.einvoice.total_tax.toFixed(2) : "",
          itm.diff_tax.toFixed(2),
          itm.books?.total_value != null ? itm.books.total_value.toFixed(2) : "",
          itm.einvoice?.total_value != null ? itm.einvoice.total_value.toFixed(2) : "",
          itm.diff_total.toFixed(2),
          itm.einvoice?.status || "NOT_ON_IRP",
          itm.books?.status || "NOT_IN_BOOKS",
          itm.audit_diagnosis.replace(/"/g, '""'),
          itm.recommended_action.replace(/"/g, '""'),
        ];
        lines.push(row.map((c) => `"${c}"`).join(","));
      }

      const csvContent = lines.join("\n");
      const filename = `EInvoice_Reconciliation_Audit_${new Date().toISOString().split("T")[0]}.csv`;

      try {
        const selectedPath = await save({
          defaultPath: filename,
          filters: [{ name: "CSV Spreadsheets", extensions: ["csv"] }],
        });

        if (selectedPath) {
          await writeTextFile(selectedPath, csvContent);
          return true;
        }
        return false;
      } catch {
        const blob = new Blob([csvContent], { type: "text/csv;charset=utf-8;" });
        const url = URL.createObjectURL(blob);
        const link = document.createElement("a");
        link.href = url;
        link.setAttribute("download", filename);
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        return true;
      }
    } catch (err) {
      console.error("Export E-Invoice audit failed:", err);
      alert(`Export failed: ${err instanceof Error ? err.message : String(err)}`);
      return false;
    }
  }
}
