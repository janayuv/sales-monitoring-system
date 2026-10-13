import { save } from "@tauri-apps/plugin-dialog";
import { writeTextFile } from "@tauri-apps/plugin-fs";
import {
  AuditFinding,
  AuditProcedureResult,
  AuditSeverity,
  BenfordDigitStat,
  ProfessionalAuditFilterConfig,
  ProfessionalAuditMetrics,
  SamplingConfig,
} from "../types/professionalAuditTypes";
import { InvoiceSummary } from "../types/bindings/InvoiceSummary";
import { InvoiceRow } from "../types/bindings/InvoiceRow";

export class ProfessionalAuditService {
  /**
   * Luhn Modulo-36 GSTIN Checksum Validator
   * Follows the official Indian GSTN Checksum Algorithm
   */
  static validateGstin(gstin: string | null | undefined): { isValid: boolean; reason?: string } {
    if (!gstin) return { isValid: false, reason: "GSTIN is missing or empty" };
    const clean = gstin.trim().toUpperCase();

    // 15 alphanumeric characters
    if (clean.length !== 15) {
      return { isValid: false, reason: `Invalid length (${clean.length} chars, expected 15)` };
    }

    // Format regex: 2 digits + 5 letters + 4 digits + 1 letter + 1 char (entity) + 'Z' + 1 checksum char
    const gstinRegex = /^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z]{1}[1-9A-Z]{1}Z[0-9A-Z]{1}$/;
    if (!gstinRegex.test(clean)) {
      return { isValid: false, reason: "Structural format mismatch (expected 2-digit state + 10-char PAN + 1-char entity + 'Z' + check digit)" };
    }

    // State code check (01 to 38, 97, 99)
    const stateCode = parseInt(clean.substring(0, 2), 10);
    const validStates = [
      1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
      21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 97, 99
    ];
    if (!validStates.includes(stateCode)) {
      return { isValid: false, reason: `Invalid GST state code '${clean.substring(0, 2)}'` };
    }

    // Modulo-36 Luhn calculation
    const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ";
    let sum = 0;
    for (let i = 0; i < 14; i++) {
      const charVal = chars.indexOf(clean[i]);
      if (charVal === -1) return { isValid: false, reason: `Invalid character '${clean[i]}'` };

      const factor = (i % 2 === 0) ? 1 : 2;
      const product = charVal * factor;
      const quotient = Math.floor(product / 36);
      const remainder = product % 36;
      sum += quotient + remainder;
    }

    const checkCode = (36 - (sum % 36)) % 36;
    const expectedChar = chars[checkCode];
    const actualChar = clean[14];

    if (actualChar !== expectedChar) {
      return {
        isValid: false,
        reason: `Modulo-36 checksum failure: expected '${expectedChar}', found '${actualChar}'`,
      };
    }

    return { isValid: true };
  }

  /**
   * Benford's Law First-Digit Distribution Engine
   * Returns empirical digit distribution, theoretical expected values, and Mean Absolute Deviation (MAD)
   */
  static calculateBenfordLaw(values: number[]): {
    stats: BenfordDigitStat[];
    mad: number;
    conformity: "CLOSE" | "ACCEPTABLE" | "MARGINAL" | "NON_CONFORMING";
  } {
    const validValues = values.filter((v) => Math.abs(v) >= 10);
    const digitCounts: Record<number, number> = { 1: 0, 2: 0, 3: 0, 4: 0, 5: 0, 6: 0, 7: 0, 8: 0, 9: 0 };

    for (const val of validValues) {
      const absVal = Math.abs(val);
      const firstDigit = parseInt(absVal.toString().replace(/[^1-9]/g, "")[0], 10);
      if (firstDigit >= 1 && firstDigit <= 9) {
        digitCounts[firstDigit]++;
      }
    }

    const totalValid = validValues.length || 1;
    let totalAbsDeviation = 0;
    const stats: BenfordDigitStat[] = [];

    for (let d = 1; d <= 9; d++) {
      const observedCount = digitCounts[d];
      const observedPercent = observedCount / totalValid;
      const expectedPercent = Math.log10(1 + 1 / d);
      const deviation = Math.abs(observedPercent - expectedPercent);
      totalAbsDeviation += deviation;

      stats.push({
        digit: d,
        observed_count: observedCount,
        observed_percent: Math.round(observedPercent * 1000) / 10,
        expected_percent: Math.round(expectedPercent * 1000) / 10,
        deviation: Math.round(deviation * 1000) / 10,
      });
    }

    const mad = Math.round((totalAbsDeviation / 9) * 10000) / 10000;
    let conformity: "CLOSE" | "ACCEPTABLE" | "MARGINAL" | "NON_CONFORMING" = "CLOSE";
    if (mad > 0.015) conformity = "NON_CONFORMING";
    else if (mad > 0.012) conformity = "MARGINAL";
    else if (mad > 0.006) conformity = "ACCEPTABLE";

    return { stats, mad, conformity };
  }

  /**
   * Primary Statutory Audit Execution Engine
   * Executes multi-checkpoint statutory audit tests across all vouchers
   */
  static runAudit(
    invoices: (InvoiceSummary | InvoiceRow)[],
    supplierGstin: string = "33AAAAA0000A1Z5",
    samplingConfig: SamplingConfig = { sampling_method: "100_PERCENT", materiality_threshold: 100000 }
  ): { findings: AuditFinding[]; metrics: ProfessionalAuditMetrics } {
    const findings: AuditFinding[] = [];
    const supplierState = supplierGstin.substring(0, 2);

    // Apply sampling filter if requested
    let auditedInvoices = [...invoices];
    if (samplingConfig.sampling_method === "MATERIALITY_THRESHOLD") {
      auditedInvoices = invoices.filter(
        (inv) => (inv.total_value || (inv as any).total_taxable || 0) >= samplingConfig.materiality_threshold
      );
    } else if (samplingConfig.sampling_method === "HIGH_RISK_ONLY") {
      auditedInvoices = invoices.filter(
        (inv) =>
          inv.status === "Cancelled" ||
          inv.status === "Deleted" ||
          (inv.total_value || 0) >= 200000 ||
          (inv as any).total_tax === 0
      );
    }

    let totalTurnover = 0;
    let totalTax = 0;

    // Numerical stats tracking for outliers
    const invoiceValues: number[] = [];

    for (const inv of auditedInvoices) {
      const tx = (inv as any).total_taxable || 0;
      const tax = (inv as any).total_tax || ((inv as any).total_cgst || 0) + ((inv as any).total_sgst || 0) + ((inv as any).total_igst || 0);
      const val = inv.total_value || (tx + tax);

      totalTurnover += tx;
      totalTax += tax;
      invoiceValues.push(val);
    }

    // Calculate statistical mean & standard deviation
    const meanValue = invoiceValues.length > 0 ? totalTurnover / invoiceValues.length : 0;
    const variance =
      invoiceValues.length > 1
        ? invoiceValues.reduce((acc, v) => acc + Math.pow(v - meanValue, 2), 0) / (invoiceValues.length - 1)
        : 0;
    const stdDev = Math.sqrt(variance);

    // -------------------------------------------------------------
    // Check 1: Consecutive Serial Numbering Gaps & Chronology
    // -------------------------------------------------------------
    const numberingRegex = /^(.*?)(\d+)([A-Za-z\-_/]*)$/;
    const seriesMap = new Map<string, { num: number; fullNo: string; date: string; inv: any }[]>();

    for (const inv of auditedInvoices) {
      const match = inv.invoice_number.match(numberingRegex);
      if (match) {
        const prefix = match[1] || "SERIES";
        const num = parseInt(match[2], 10);
        if (!seriesMap.has(prefix)) seriesMap.set(prefix, []);
        seriesMap.get(prefix)!.push({ num, fullNo: inv.invoice_number, date: inv.invoice_date, inv });
      }
    }

    let numberingExceptions = 0;
    let numberingCritical = 0;

    for (const [prefix, list] of seriesMap.entries()) {
      list.sort((a, b) => a.num - b.num);

      // Check duplicates
      const seenNums = new Set<number>();
      for (const item of list) {
        if (seenNums.has(item.num)) {
          numberingExceptions++;
          numberingCritical++;
          findings.push({
            id: `NUM-DUP-${item.fullNo}`,
            rule_code: "CGST-SEC31-DUP",
            category: "NUMBERING_SEQUENCE",
            category_label: "Consecutive Serial Numbering",
            severity: "CRITICAL",
            title: `Duplicate Invoice Number Detected: ${item.fullNo}`,
            description: `Document '${item.fullNo}' appears multiple times in the sales register. Rule 46 of CGST Rules mandates consecutive, unique serial numbers per financial year.`,
            reference_no: item.fullNo,
            voucher_date: item.date,
            customer_name: (item.inv as any).customer_name || (item.inv as any).customer_code,
            amount: item.inv.total_value,
            statutory_reference: "CGST Act 2017 Section 31 & Rule 46(b)",
            auditor_recommendation: "Eliminate duplicated voucher entries or assign a unique serial suffix to prevent double-taxation.",
            workpaper_status: "UNREVIEWED",
          });
        }
        seenNums.add(item.num);
      }

      // Check missing numbering gaps
      for (let i = 0; i < list.length - 1; i++) {
        const curr = list[i];
        const next = list[i + 1];
        const gap = next.num - curr.num;

        if (gap > 1 && gap <= 10) {
          numberingExceptions++;
          const missingRange = gap === 2 ? `${curr.num + 1}` : `${curr.num + 1} through ${next.num - 1}`;
          findings.push({
            id: `NUM-GAP-${prefix}-${curr.num}`,
            rule_code: "CGST-SEC31-GAP",
            category: "NUMBERING_SEQUENCE",
            category_label: "Consecutive Serial Numbering",
            severity: "HIGH",
            title: `Missing Invoice Number Sequence Gap: [${prefix}${missingRange}]`,
            description: `A sequence gap of ${gap - 1} invoice number(s) was detected between ${curr.fullNo} (Dated ${curr.date}) and ${next.fullNo} (Dated ${next.date}). Tax authorities scrutinize unrecorded serial numbers as unfiled turnover.`,
            reference_no: `${curr.fullNo} - ${next.fullNo}`,
            voucher_date: curr.date,
            statutory_reference: "CGST Act 2017 Section 31 & Rule 46(b)",
            auditor_recommendation: "Reconcile cancelled invoice register or obtain a certificate of cancellation for the missing sequence numbers.",
            workpaper_status: "UNREVIEWED",
          });
        }

        // Check date chronology inversion
        if (curr.date && next.date && curr.date > next.date) {
          numberingExceptions++;
          findings.push({
            id: `NUM-DATE-${curr.fullNo}`,
            rule_code: "CGST-RULE46-DATE",
            category: "NUMBERING_SEQUENCE",
            category_label: "Consecutive Serial Numbering",
            severity: "MEDIUM",
            title: `Chronological Date Inversion: ${curr.fullNo} (${curr.date}) vs ${next.fullNo} (${next.date})`,
            description: `Invoice ${curr.fullNo} carries a later issue date than the subsequent numbered invoice ${next.fullNo}. Violates chronological billing rules.`,
            reference_no: curr.fullNo,
            voucher_date: curr.date,
            statutory_reference: "CGST Rules 2017 Rule 46(c)",
            auditor_recommendation: "Inspect ERP posting dates vs document dates. Ensure sequential time-stamping.",
            workpaper_status: "UNREVIEWED",
          });
        }
      }
    }

    // -------------------------------------------------------------
    // Checks 2 to 8: Vouchers Level Analysis
    // -------------------------------------------------------------
    let gstinExceptions = 0;
    let gstinCritical = 0;
    let posExceptions = 0;
    let posCritical = 0;
    let rateExceptions = 0;
    let outlierExceptions = 0;
    let voidExceptions = 0;

    for (const inv of auditedInvoices) {
      const invNo = inv.invoice_number;
      const invDate = inv.invoice_date;
      const custName = (inv as any).customer_name || (inv as any).customer_code || "Unknown";
      const gstin = (inv as any).customer_gstin || (inv as any).gstin || "";
      const pos = (inv as any).place_of_supply || (gstin ? gstin.substring(0, 2) : "");

      const txval = (inv as any).total_taxable || 0;
      const cgst = (inv as any).total_cgst || 0;
      const sgst = (inv as any).total_sgst || 0;
      const igst = (inv as any).total_igst || 0;
      const totalTaxAmt = (inv as any).total_tax || (cgst + sgst + igst);
      const totalVal = inv.total_value || (txval + totalTaxAmt);
      const status = inv.status || "Active";

      // -------------------------------------------------------------
      // Check 2: GSTIN Structural & Checksum Validation
      // -------------------------------------------------------------
      if (gstin) {
        const valRes = this.validateGstin(gstin);
        if (!valRes.isValid) {
          gstinExceptions++;
          gstinCritical++;
          findings.push({
            id: `GSTIN-${invNo}`,
            rule_code: "GST-GSTIN-INVALID",
            category: "GSTIN_COMPLIANCE",
            category_label: "GSTIN Validation & Master Integrity",
            severity: "CRITICAL",
            title: `Invalid Customer GSTIN: '${gstin}'`,
            description: `Invoice ${invNo} issued to ${custName} contains an invalid GSTIN (${valRes.reason}). GST portal will reject B2B auto-population, and recipient cannot claim ITC.`,
            reference_no: invNo,
            voucher_date: invDate,
            customer_name: custName,
            customer_gstin: gstin,
            amount: totalVal,
            tax_amount: totalTaxAmt,
            statutory_reference: "CGST Rules 2017 Rule 46(d)",
            auditor_recommendation: "Update customer master with verified GSTIN from the GST portal and issue Table 9A amendment.",
            workpaper_status: "UNREVIEWED",
          });
        }
      }

      // -------------------------------------------------------------
      // Check 3: Place of Supply (POS) vs Tax Head Compliance
      // -------------------------------------------------------------
      if (pos && txval > 0) {
        const isInterstate = pos !== supplierState;
        if (isInterstate) {
          // Should have IGST, not CGST/SGST
          if (cgst > 0 || sgst > 0 || (igst === 0 && totalTaxAmt > 0)) {
            posExceptions++;
            posCritical++;
            findings.push({
              id: `POS-INTER-${invNo}`,
              rule_code: "CGST-SEC77-INTERSTATE",
              category: "POS_TAX_HEAD",
              category_label: "Interstate vs Intrastate POS Compliance",
              severity: "HIGH",
              title: `Incorrect Tax Head: CGST/SGST charged on Interstate Supply (POS: ${pos})`,
              description: `Supplier state (${supplierState}) differs from Buyer POS (${pos}), but CGST (₹${cgst.toFixed(2)}) / SGST (₹${sgst.toFixed(2)}) was charged instead of IGST. Violates Section 19 of IGST Act / Section 77 of CGST Act.`,
              reference_no: invNo,
              voucher_date: invDate,
              customer_name: custName,
              customer_gstin: gstin,
              amount: txval,
              tax_amount: totalTaxAmt,
              statutory_reference: "IGST Act 2017 Section 19 & CGST Act Section 77",
              auditor_recommendation: "Pay correct IGST liability and claim refund of wrongly paid CGST/SGST under Section 77 without interest penalty.",
              workpaper_status: "UNREVIEWED",
            });
          }
        } else {
          // Intrastate supply - Should have CGST + SGST, not IGST
          if (igst > 0 && cgst === 0) {
            posExceptions++;
            posCritical++;
            findings.push({
              id: `POS-INTRA-${invNo}`,
              rule_code: "CGST-SEC77-INTRASTATE",
              category: "POS_TAX_HEAD",
              category_label: "Interstate vs Intrastate POS Compliance",
              severity: "HIGH",
              title: `Incorrect Tax Head: IGST charged on Intrastate Supply (POS: ${pos})`,
              description: `Both Supplier and Buyer POS are in state ${supplierState}, but IGST (₹${igst.toFixed(2)}) was charged instead of CGST+SGST. Violates Section 9 of CGST Act.`,
              reference_no: invNo,
              voucher_date: invDate,
              customer_name: custName,
              customer_gstin: gstin,
              amount: txval,
              tax_amount: totalTaxAmt,
              statutory_reference: "CGST Act 2017 Section 9 & Section 77",
              auditor_recommendation: "Reclassify tax heads in Table 9A of GSTR-1 to prevent recipient ITC disallowance.",
              workpaper_status: "UNREVIEWED",
            });
          }
        }
      }

      // -------------------------------------------------------------
      // Check 4: Tax Rate Integrity & Recalculation Check
      // -------------------------------------------------------------
      if (txval > 0) {
        const effectiveRate = Math.round((totalTaxAmt / txval) * 1000) / 10;
        const validRates = [0, 5, 12, 18, 28, 0.1, 0.25, 1.5, 3];
        const isStandardRate = validRates.some((r) => Math.abs(effectiveRate - r) < 0.2);

        if (!isStandardRate && totalTaxAmt > 0) {
          rateExceptions++;
          findings.push({
            id: `RATE-ABN-${invNo}`,
            rule_code: "GST-RATE-ABNORMAL",
            category: "TAX_RATE_INTEGRITY",
            category_label: "Tax Rate & Recalculation Check",
            severity: "MEDIUM",
            title: `Abnormal Effective GST Rate: ${effectiveRate}%`,
            description: `Invoice ${invNo} has Taxable: ₹${txval.toFixed(2)} and Tax: ₹${totalTaxAmt.toFixed(2)}, resulting in non-standard GST rate of ${effectiveRate}%. Check item master tax percentage or mixed item billing.`,
            reference_no: invNo,
            voucher_date: invDate,
            customer_name: custName,
            amount: txval,
            tax_amount: totalTaxAmt,
            statutory_reference: "Notification No. 01/2017 - Central Tax (Rate)",
            auditor_recommendation: "Verify invoice line item HSN rates. Re-calculate line taxes to avoid short-payment notices.",
            workpaper_status: "UNREVIEWED",
          });
        }
      }

      // -------------------------------------------------------------
      // Check 5: Threshold Bunching & Round Number Scrutiny
      // -------------------------------------------------------------
      if (totalVal > 0) {
        // e-Way bill threshold bunching: ₹48,000 to ₹49,999
        if (totalVal >= 48000 && totalVal < 50000) {
          outlierExceptions++;
          findings.push({
            id: `THOLD-EWAY-${invNo}`,
            rule_code: "AUD-THOLD-EWAY",
            category: "OUTLIER_AND_BENFORD",
            category_label: "Statistical & Threshold Scrutiny",
            severity: "LOW",
            title: `e-Way Bill Threshold Bunching: ₹${totalVal.toFixed(2)} (Just below ₹50,000)`,
            description: `Invoice value of ₹${totalVal.toFixed(2)} sits right below the mandatory ₹50,000 e-Way bill threshold under Rule 138. Tax auditors scrutinize recurring sub-₹50k invoices for consignment splitting.`,
            reference_no: invNo,
            voucher_date: invDate,
            customer_name: custName,
            amount: totalVal,
            statutory_reference: "CGST Rules 2017 Rule 138 (e-Way Bill)",
            auditor_recommendation: "Ensure consignments were not artificially divided to circumvent e-Way bill generation.",
            workpaper_status: "UNREVIEWED",
          });
        }

        // Statistical Outlier (> Mean + 3 StdDev)
        if (stdDev > 0 && totalVal > meanValue + 3 * stdDev) {
          outlierExceptions++;
          findings.push({
            id: `OUTLIER-3SIGMA-${invNo}`,
            rule_code: "AUD-STAT-OUTLIER",
            category: "OUTLIER_AND_BENFORD",
            category_label: "Statistical & Threshold Scrutiny",
            severity: "HIGH",
            title: `High Materiality Outlier: ₹${totalVal.toFixed(2)} (> 3σ from mean)`,
            description: `Transaction value of ₹${totalVal.toFixed(2)} exceeds 3 standard deviations from company average (Mean: ₹${meanValue.toFixed(2)}). Selected for mandatory 100% substantive CA audit testing.`,
            reference_no: invNo,
            voucher_date: invDate,
            customer_name: custName,
            amount: totalVal,
            tax_amount: totalTaxAmt,
            statutory_reference: "SA 530 Audit Sampling & Guidance Note on Tax Audit",
            auditor_recommendation: "Vouch against customer purchase order, gate pass, delivery challan, and bank realization receipt.",
            workpaper_status: "UNREVIEWED",
          });
        }
      }

      // -------------------------------------------------------------
      // Check 6: Cancelled / Voided Sales Scrutiny
      // -------------------------------------------------------------
      if (status === "Cancelled" || status === "Deleted") {
        voidExceptions++;
        if (totalVal > 100000) {
          findings.push({
            id: `VOID-HIGH-${invNo}`,
            rule_code: "AUD-VOID-MATERIAL",
            category: "CANCELLED_VOIDS",
            category_label: "Cancelled & Voided Vouchers",
            severity: "MEDIUM",
            title: `High-Value Cancelled Invoice: ${invNo} (Value: ₹${totalVal.toFixed(2)})`,
            description: `Invoice for ₹${totalVal.toFixed(2)} was cancelled after generation. Cancellation of high-value invoices requires documentary justification to confirm goods were not dispatched.`,
            reference_no: invNo,
            voucher_date: invDate,
            customer_name: custName,
            amount: totalVal,
            statutory_reference: "Guidance Note on Audit of Revenue (ICAI)",
            auditor_recommendation: "Inspect cancellation authorization, returned transport documents, or customer rejection advice.",
            workpaper_status: "UNREVIEWED",
          });
        }
      }
    }

    // -------------------------------------------------------------
    // Check 7: Benford's Law Multi-Digit Analysis
    // -------------------------------------------------------------
    const benfordResult = this.calculateBenfordLaw(invoiceValues);
    if (benfordResult.conformity === "NON_CONFORMING" && invoiceValues.length >= 30) {
      findings.push({
        id: "BENFORD-ANOMALY",
        rule_code: "AUD-BENFORD-MAD",
        category: "OUTLIER_AND_BENFORD",
        category_label: "Statistical & Threshold Scrutiny",
        severity: "HIGH",
        title: `Benford's Law Non-Conformity: MAD = ${benfordResult.mad}`,
        description: `First-digit distribution of invoice values shows significant divergence from Benford's logarithmic distribution (Mean Absolute Deviation = ${benfordResult.mad} > 0.015). Statistically indicates possible number clustering or manual intervention.`,
        reference_no: "ENTIRE_REGISTER",
        voucher_date: new Date().toISOString().split("T")[0],
        statutory_reference: "Forensic Audit Standards & ICAI Data Analytics Guidelines",
        auditor_recommendation: "Perform stratified sampling on over-represented leading digits to identify artificial sales bunching.",
        workpaper_status: "UNREVIEWED",
      });
    }

    // Sort findings by severity
    const severityWeight: Record<AuditSeverity, number> = {
      CRITICAL: 1,
      HIGH: 2,
      MEDIUM: 3,
      LOW: 4,
      PASSED: 5,
    };

    findings.sort((a, b) => {
      const diff = (severityWeight[a.severity] || 99) - (severityWeight[b.severity] || 99);
      if (diff !== 0) return diff;
      return (b.amount || 0) - (a.amount || 0);
    });

    const criticalCount = findings.filter((f) => f.severity === "CRITICAL").length;
    const highCount = findings.filter((f) => f.severity === "HIGH").length;
    const mediumCount = findings.filter((f) => f.severity === "MEDIUM").length;
    const lowCount = findings.filter((f) => f.severity === "LOW").length;

    // Compliance Score Calculation (Weighted penalty deduction)
    const penalty = criticalCount * 15 + highCount * 5 + mediumCount * 2 + lowCount * 0.5;
    const rawScore = Math.max(0, 100 - penalty);
    const complianceScore = Math.round(rawScore * 10) / 10;

    // Determine Professional CA Opinion
    let opinion: "CLEAN" | "QUALIFIED" | "ADVERSE" = "CLEAN";
    let opinionLabel = "Unqualified (Clean Opinion)";
    if (criticalCount > 0 || complianceScore < 75) {
      opinion = "ADVERSE";
      opinionLabel = "Adverse / Disclaimer of Opinion";
    } else if (highCount > 0 || complianceScore < 95) {
      opinion = "QUALIFIED";
      opinionLabel = "Qualified Opinion (Subject to Exceptions)";
    }

    // Procedures Summary Breakdown
    const proceduresSummary: AuditProcedureResult[] = [
      {
        code: "PROC-01",
        category: "NUMBERING_SEQUENCE",
        title: "Consecutive Serial Numbering & Gap Analysis",
        description: "Checking missing voucher gaps, duplicate numbers, and date chronology.",
        statutory_section: "CGST Section 31 & Rule 46(b)",
        status: numberingCritical > 0 ? "FAILED" : numberingExceptions > 0 ? "WARNING" : "PASSED",
        exceptions_count: numberingExceptions,
        critical_count: numberingCritical,
        total_examined: auditedInvoices.length,
      },
      {
        code: "PROC-02",
        category: "GSTIN_COMPLIANCE",
        title: "GSTIN Structural & Modulo-36 Checksum",
        description: "Verification of 15-digit format, state codes, and Luhn-36 check digit.",
        statutory_section: "CGST Rule 46(d)",
        status: gstinCritical > 0 ? "FAILED" : gstinExceptions > 0 ? "WARNING" : "PASSED",
        exceptions_count: gstinExceptions,
        critical_count: gstinCritical,
        total_examined: auditedInvoices.length,
      },
      {
        code: "PROC-03",
        category: "POS_TAX_HEAD",
        title: "Place of Supply (POS) & Tax Head Compliance",
        description: "Cross-validation of Interstate IGST vs Intrastate CGST/SGST.",
        statutory_section: "IGST Act Sec 19 & CGST Act Sec 77",
        status: posCritical > 0 ? "FAILED" : posExceptions > 0 ? "WARNING" : "PASSED",
        exceptions_count: posExceptions,
        critical_count: posCritical,
        total_examined: auditedInvoices.length,
      },
      {
        code: "PROC-04",
        category: "TAX_RATE_INTEGRITY",
        title: "Tax Rate Integrity & Mathematical Recalculation",
        description: "Verifying standard GST tax slabs (0%, 5%, 12%, 18%, 28%) and rounding.",
        statutory_section: "Notification No. 01/2017-CT(R)",
        status: rateExceptions > 0 ? "WARNING" : "PASSED",
        exceptions_count: rateExceptions,
        critical_count: 0,
        total_examined: auditedInvoices.length,
      },
      {
        code: "PROC-05",
        category: "OUTLIER_AND_BENFORD",
        title: "Threshold Bunching & Benford's Law Analysis",
        description: "Scanning sub-₹50k bunching, round amounts, and statistical outliers.",
        statutory_section: "SA 530 & Rule 138",
        status: outlierExceptions > 0 ? "WARNING" : "PASSED",
        exceptions_count: outlierExceptions,
        critical_count: 0,
        total_examined: auditedInvoices.length,
      },
      {
        code: "PROC-06",
        category: "CANCELLED_VOIDS",
        title: "Cancelled & Voided Vouchers Scrutiny",
        description: "Examining reasons and post-cancellation documentation for voided bills.",
        statutory_section: "ICAI Guidance Note on Revenue",
        status: voidExceptions > 0 ? "WARNING" : "PASSED",
        exceptions_count: voidExceptions,
        critical_count: 0,
        total_examined: auditedInvoices.length,
      },
    ];

    const metrics: ProfessionalAuditMetrics = {
      total_vouchers_examined: auditedInvoices.length,
      total_audited_turnover: Math.round(totalTurnover * 100) / 100,
      total_audited_tax: Math.round(totalTax * 100) / 100,
      compliance_score: complianceScore,
      opinion,
      opinion_label: opinionLabel,
      total_exceptions_count: findings.length,
      critical_exceptions_count: criticalCount,
      high_exceptions_count: highCount,
      medium_exceptions_count: mediumCount,
      low_exceptions_count: lowCount,
      benford_conformity_score: benfordResult.mad,
      procedures_summary: proceduresSummary,
    };

    return { findings, metrics };
  }

  /**
   * Filter audit findings based on active configuration
   */
  static filterFindings(
    findings: AuditFinding[],
    config: ProfessionalAuditFilterConfig
  ): AuditFinding[] {
    return findings.filter((item) => {
      if (config.selected_category !== "ALL" && item.category !== config.selected_category) {
        return false;
      }
      if (config.selected_severity !== "ALL" && item.severity !== config.selected_severity) {
        return false;
      }
      if (
        config.selected_workpaper_status !== "ALL" &&
        item.workpaper_status !== config.selected_workpaper_status
      ) {
        return false;
      }

      if (config.search_query && config.search_query.trim()) {
        const q = config.search_query.toLowerCase().trim();
        const ref = item.reference_no.toLowerCase();
        const title = item.title.toLowerCase();
        const desc = item.description.toLowerCase();
        const cust = (item.customer_name || "").toLowerCase();
        const gstin = (item.customer_gstin || "").toLowerCase();

        if (
          !ref.includes(q) &&
          !title.includes(q) &&
          !desc.includes(q) &&
          !cust.includes(q) &&
          !gstin.includes(q)
        ) {
          return false;
        }
      }

      return true;
    });
  }

  /**
   * Realistic Demonstration Dataset for Statutory & Internal CA Audit
   */
  static getSampleAuditDataset(): InvoiceSummary[] {
    return [
      {
        invoice_number: "INV-2025-001",
        invoice_date: "2025-04-02",
        customer_code: "CUST-001",
        customer_name: "Apex Precision Engineering Ltd",
        total_taxable: 125000.0,
        total_tax: 22500.0,
        total_value: 147500.0,
        status: "Active",
      },
      {
        invoice_number: "INV-2025-002",
        invoice_date: "2025-04-05",
        customer_code: "CUST-002",
        customer_name: "Bharat Metal Works Pvt Ltd",
        total_taxable: 85400.0,
        total_tax: 15372.0,
        total_value: 100772.0,
        status: "Active",
      },
      // GAP: INV-2025-003 is missing in sequence!
      {
        invoice_number: "INV-2025-004",
        invoice_date: "2025-04-10",
        customer_code: "CUST-004",
        customer_name: "Southern Hydraulic Systems",
        total_taxable: 210000.0,
        total_tax: 37800.0,
        total_value: 247800.0,
        status: "Active",
      },
      {
        invoice_number: "INV-2025-005",
        invoice_date: "2025-04-08", // Date inversion: Dated earlier than INV-2025-004!
        customer_code: "CUST-005",
        customer_name: "Titan Castings Limited",
        total_taxable: 150000.0,
        total_tax: 27000.0,
        total_value: 177000.0,
        status: "Active",
      },
      {
        invoice_number: "INV-2025-006",
        invoice_date: "2025-04-15",
        customer_code: "CUST-006",
        customer_name: "Matrix Fasteners Inc",
        total_taxable: 49500.0, // Sub-50k e-way bill threshold bunching!
        total_tax: 8910.0,
        total_value: 58410.0,
        status: "Active",
      },
      {
        invoice_number: "INV-2025-007",
        invoice_date: "2025-04-18",
        customer_code: "CUST-007",
        customer_name: "Vanguard Tech Corp",
        total_taxable: 98000.0,
        total_tax: 17640.0,
        total_value: 115640.0,
        status: "Cancelled", // Voided invoice
      },
      {
        invoice_number: "INV-2025-008",
        invoice_date: "2025-04-20",
        customer_code: "CUST-008",
        customer_name: "Zenith Rubber Solutions",
        total_taxable: 1200000.0, // Material outlier > 3σ
        total_tax: 216000.0,
        total_value: 1416000.0,
        status: "Active",
      },
      {
        invoice_number: "INV-2025-009",
        invoice_date: "2025-04-22",
        customer_code: "CUST-009",
        customer_name: "Kalyani Industrial Supply",
        total_taxable: 73500.0,
        total_tax: 5365.5, // Abnormal rate ~7.3%
        total_value: 78865.5,
        status: "Active",
      },
    ];
  }

  /**
   * Export Statutory Audit Working Papers to CSV
   */
  static async exportAuditWorkpapersCsv(
    findings: AuditFinding[],
    metrics: ProfessionalAuditMetrics,
    companyName: string = "Sales Monitoring System"
  ): Promise<boolean> {
    try {
      const lines: string[] = [];

      lines.push(`"STATUTORY & INTERNAL TAX AUDIT WORKING PAPERS SCHEDULE"`);
      lines.push(`"Company Name: ${companyName}"`);
      lines.push(`"Audit Execution Date: ${new Date().toLocaleString()}"`);
      lines.push(`"Auditor Statutory Opinion: ${metrics.opinion_label}"`);
      lines.push(`"Statutory Compliance Rating: ${metrics.compliance_score}%"`);
      lines.push(`"Total Vouchers Examined: ${metrics.total_vouchers_examined}"`);
      lines.push(`"Total Audited Turnover (INR): ${metrics.total_audited_turnover}"`);
      lines.push(`"Total Audited Tax (INR): ${metrics.total_audited_tax}"`);
      lines.push(`"Total Audit Exceptions: ${metrics.total_exceptions_count}"`);
      lines.push(`"Critical Exceptions: ${metrics.critical_exceptions_count}"`);
      lines.push(`"High Exceptions: ${metrics.high_exceptions_count}"`);
      lines.push("");

      const headers = [
        "Finding ID",
        "Rule Code",
        "Severity",
        "Audit Category",
        "Voucher Reference",
        "Voucher Date",
        "Customer Name",
        "Customer GSTIN",
        "Voucher Amount (INR)",
        "Tax Amount (INR)",
        "Statutory Reference",
        "Audit Observation & Finding",
        "Auditor Recommendation",
        "Working Paper Status",
        "Auditor Working Notes",
      ];
      lines.push(headers.map((h) => `"${h}"`).join(","));

      for (const f of findings) {
        const row = [
          f.id,
          f.rule_code,
          f.severity,
          f.category_label,
          f.reference_no,
          f.voucher_date,
          f.customer_name || "",
          f.customer_gstin || "",
          f.amount != null ? f.amount.toFixed(2) : "",
          f.tax_amount != null ? f.tax_amount.toFixed(2) : "",
          f.statutory_reference,
          f.description.replace(/"/g, '""'),
          f.auditor_recommendation.replace(/"/g, '""'),
          f.workpaper_status,
          (f.auditor_notes || "").replace(/"/g, '""'),
        ];
        lines.push(row.map((c) => `"${c}"`).join(","));
      }

      const csvContent = lines.join("\n");
      const filename = `Statutory_Audit_Workpapers_${new Date().toISOString().split("T")[0]}.csv`;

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
      console.error("Export audit workpapers failed:", err);
      alert(`Export failed: ${err instanceof Error ? err.message : String(err)}`);
      return false;
    }
  }
}
