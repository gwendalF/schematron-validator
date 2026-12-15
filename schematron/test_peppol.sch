<?xml version="1.0" encoding="UTF-8"?>
<!-- Mini-Schematron d'exemple (style Peppol BIS 3) pour les tests unitaires. -->
<schema xmlns="http://purl.oclc.org/dsdl/schematron" queryBinding="xslt2">
  <ns prefix="cbc" uri="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"/>
  <ns prefix="cac" uri="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"/>
  <ns prefix="ubl" uri="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"/>
  <ns prefix="xs" uri="http://www.w3.org/2001/XMLSchema"/>

  <!-- variable globale (évaluée une fois par document) -->
  <let name="documentCurrency" value="normalize-space(/*/cbc:DocumentCurrencyCode)"/>

  <pattern id="test-rules">
    <rule context="/ubl:Invoice">
      <!-- balise vide -->
      <assert id="T-01" flag="fatal" test="normalize-space(cbc:ID) != ''">[T-01] L'identifiant de facture ne doit pas être vide.</assert>
      <assert id="T-02" flag="fatal" test="count(cac:InvoiceLine) &gt;= 1">[T-02] Une facture doit contenir au moins une ligne.</assert>
      <!-- report : se déclenche quand le test est vrai -->
      <report id="T-03" flag="warning" test="string-length(cbc:Note) &gt; 100">[T-03] La note dépasse 100 caractères.</report>
    </rule>

    <rule context="cac:LegalMonetaryTotal">
      <!-- variable locale -->
      <let name="lineSum" value="sum(../cac:InvoiceLine/xs:decimal(cbc:LineExtensionAmount))"/>
      <assert id="T-04" flag="fatal" test="xs:decimal(cbc:LineExtensionAmount) = $lineSum">[T-04] Le total HT doit égaler la somme des lignes.</assert>
    </rule>

    <rule context="cac:InvoiceLine">
      <!-- calcul de montant avec round() -->
      <assert id="T-05" flag="fatal"
        test="xs:decimal(cbc:LineExtensionAmount) = round(xs:decimal(cbc:InvoicedQuantity) * xs:decimal(cac:Price/cbc:PriceAmount) div (if (cac:Price/cbc:BaseQuantity) then xs:decimal(cac:Price/cbc:BaseQuantity) else 1) * 100) div 100">[T-05] Montant de ligne = quantité × prix (arrondi à 2 décimales).</assert>
      <assert id="T-06" flag="fatal" test="not(cbc:LineExtensionAmount) or string-length(substring-after(cbc:LineExtensionAmount, '.')) &lt;= 2">[T-06] Au plus 2 décimales.</assert>
    </rule>

    <rule context="cbc:*[@currencyID]">
      <!-- devise : @currencyID + matches() + variable globale -->
      <assert id="T-07" flag="fatal" test="matches(@currencyID, '^[A-Z]{3}$')">[T-07] Code devise ISO 4217 attendu.</assert>
      <assert id="T-08" flag="fatal" test="@currencyID = $documentCurrency">[T-08] Tous les montants doivent être dans la devise du document.</assert>
    </rule>
  </pattern>
</schema>
