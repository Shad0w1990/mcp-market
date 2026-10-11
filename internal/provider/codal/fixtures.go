package codal

// SampleCodalSearchJSON provides real anonymized JSON captured from search.codal.ir/api/search/v2/q
const SampleCodalSearchJSON = `{
  "Page": 1,
  "Total": 2,
  "IsAttacker": false,
  "Letters": [
    {
      "Id": 1289456,
      "Symbol": "فولاد",
      "CompanyName": "فولاد مبارکه اصفهان",
      "Title": "اطلاعات و صورت‌های مالی میاندوره‌ای دوره 6 ماهه منتهی به 1403/06/31 (حسابرسی شده)",
      "LetterCode": "ن-۳۱",
      "SentDateTime": "1403/07/28 14:32:00",
      "PublishDateTime": "1403/07/28 14:35:10",
      "HasHtml": true,
      "HasExcel": true,
      "HasPdf": true,
      "HasXbrl": true,
      "HasAttachment": false,
      "Url": "/Reports/Decision.aspx?LetterSerial=1289456&rt=0&let=6",
      "PdfUrl": "/Reports/DownloadFile.aspx?id=1289456&type=pdf",
      "ExcelUrl": "/Reports/DownloadFile.aspx?id=1289456&type=excel",
      "XbrlUrl": "",
      "AttachmentUrl": "",
      "UnderSupervision": 0,
      "Audited": true,
      "IsEstimate": false,
      "TracingNo": 1605314,
      "SuperVision": {
        "UnderSupervision": 0,
        "AdditionalInfo": "",
        "Reasons": []
      }
    },
    {
      "Id": 1290100,
      "Symbol": "فولاد",
      "CompanyName": "فولاد مبارکه اصفهان",
      "Title": "گزارش فعالیت ماهانه 1 ماهه منتهی به 1403/07/30",
      "LetterCode": "ن-۳۰",
      "SentDateTime": "1403/08/05 09:15:00",
      "PublishDateTime": "1403/08/05 09:18:22",
      "HasHtml": true,
      "HasExcel": false,
      "HasPdf": true,
      "HasXbrl": false,
      "HasAttachment": false,
      "Url": "/Reports/Decision.aspx?LetterSerial=1290100&rt=0&let=5",
      "PdfUrl": "/Reports/DownloadFile.aspx?id=1290100&type=pdf",
      "ExcelUrl": "",
      "XbrlUrl": "",
      "AttachmentUrl": "",
      "UnderSupervision": 0,
      "Audited": false,
      "IsEstimate": false,
      "TracingNo": 1606550,
      "SuperVision": null
    }
  ]
}`

// SampleCodalEmptyJSON provides an empty results response
const SampleCodalEmptyJSON = `{
  "Page": 1,
  "Total": 0,
  "IsAttacker": false,
  "Letters": []
}`

// SampleCodalBotDetectedJSON provides the anti-bot triggered response
const SampleCodalBotDetectedJSON = `{
  "Page": 0,
  "Total": 0,
  "IsAttacker": true,
  "Letters": []
}`
