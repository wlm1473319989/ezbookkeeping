package wechat

import (
	"strings"

	"github.com/mayswind/ezbookkeeping/pkg/converters/datatable"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/locales"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const wechatPayTransactionDataCsvFileHeader = "\u5fae\u4fe1\u652f\u4ed8\u8d26\u5355\u660e\u7ec6"
const wechatPayTransactionDataHeaderStartContentBeginning = "\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u5fae\u4fe1\u652f\u4ed8\u8d26\u5355\u660e\u7ec6\u5217\u8868\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d\u002d"

const wechatPayTransactionTimeColumnName = "\u4ea4\u6613\u65f6\u95f4"
const wechatPayTransactionCategoryColumnName = "\u4ea4\u6613\u7c7b\u578b"
const wechatPayTransactionProductNameColumnName = "\u5546\u54c1"
const wechatPayTransactionTypeColumnName = "\u6536\u002f\u652f"
const wechatPayTransactionAmountColumnName = "\u91d1\u989d\u0028\u5143\u0029"
const wechatPayTransactionRelatedAccountColumnName = "\u652f\u4ed8\u65b9\u5f0f"
const wechatPayTransactionStatusColumnName = "\u5f53\u524d\u72b6\u6001"
const wechatPayTransactionDescriptionColumnName = "\u5907\u6ce8"
const wechatPayTransactionDataCategoryTransferToWeChatWallet = "\u96f6\u94b1\u5145\u503c"
const wechatPayTransactionDataCategoryTransferFromWeChatWallet = "\u96f6\u94b1\u63d0\u73b0"
const wechatPayTransactionDataCategoryCreditCardRepayment = "\u4fe1\u7528\u5361\u8fd8\u6b3e"

const wechatPayTransactionDataStatusRefundName = "\u9000\u6b3e"
const wechatPayTransactionCategoryRefundSuffix = "-\u9000\u6b3e"
const wechatPayTransactionCategoryQRCodeFullWidthIndicator = "\u4e8c\u7ef4\u7801\uff1a"
const wechatPayTransactionCategoryQRCodeHalfWidthIndicator = "\u4e8c\u7ef4\u7801\u003a"
const wechatPayTransactionCategoryQRCodeKeyword = "\u4e8c\u7ef4\u7801"
const wechatPayTransactionDefaultCategoryName = "\u5fae\u4fe1"
const wechatPayTransactionRefundMappedSubCategoryName = "\u6709\u9000\u6b3e"
const wechatPayTransactionQRCodeMappedSubCategoryName = "\u4e8c\u7ef4\u7801\u6536\u4ed8\u6b3e"
const wechatPayTransactionRedPacketMappedSubCategoryName = "\u7ea2\u5305"
const wechatPayTransactionTopUpWithdrawMappedSubCategoryName = "\u5145\u503c\u63d0\u73b0"

var wechatPayTransactionSupportedColumns = map[datatable.TransactionDataTableColumn]bool{
	datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TIME:     true,
	datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TYPE:     true,
	datatable.TRANSACTION_DATA_TABLE_CATEGORY:             true,
	datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY:         true,
	datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME:         true,
	datatable.TRANSACTION_DATA_TABLE_AMOUNT:               true,
	datatable.TRANSACTION_DATA_TABLE_RELATED_ACCOUNT_NAME: true,
	datatable.TRANSACTION_DATA_TABLE_DESCRIPTION:          true,
}

var wechatPayTransactionTypeNameMapping = map[models.TransactionType]string{
	models.TRANSACTION_TYPE_INCOME:   "\u6536\u5165",
	models.TRANSACTION_TYPE_EXPENSE:  "\u652f\u51fa",
	models.TRANSACTION_TYPE_TRANSFER: "/",
}

// weChatPayTransactionDataRowParser defines the structure of wechat pay transaction data row parser
type weChatPayTransactionDataRowParser struct {
	existedOriginalDataColumns map[string]bool
}

// Parse returns the converted transaction data row
func (p *weChatPayTransactionDataRowParser) Parse(ctx core.Context, user *models.User, dataRow datatable.CommonDataTableRow, rowId string) (rowData map[datatable.TransactionDataTableColumn]string, rowDataValid bool, err error) {
	if dataRow.GetData(wechatPayTransactionTypeColumnName) != wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_INCOME] &&
		dataRow.GetData(wechatPayTransactionTypeColumnName) != wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_EXPENSE] &&
		dataRow.GetData(wechatPayTransactionTypeColumnName) != wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_TRANSFER] {
		log.Warnf(ctx, "[wechat_pay_transaction_data_row_parser.Parse] skip parsing transaction in row \"%s\", because type is \"%s\"", rowId, dataRow.GetData(wechatPayTransactionTypeColumnName))
		return nil, false, nil
	}

	data := make(map[datatable.TransactionDataTableColumn]string, len(wechatPayTransactionSupportedColumns))

	transactionTypeValue := ""

	if p.hasOriginalColumn(wechatPayTransactionTypeColumnName) {
		transactionTypeValue = dataRow.GetData(wechatPayTransactionTypeColumnName)
	}

	statusName := ""

	if p.hasOriginalColumn(wechatPayTransactionStatusColumnName) {
		statusName = strings.TrimSpace(dataRow.GetData(wechatPayTransactionStatusColumnName))
	}

	productNameValue := ""

	if p.hasOriginalColumn(wechatPayTransactionProductNameColumnName) {
		productNameValue = strings.TrimSpace(dataRow.GetData(wechatPayTransactionProductNameColumnName))
	}

	descriptionValue := ""

	if p.hasOriginalColumn(wechatPayTransactionDescriptionColumnName) {
		descriptionValue = strings.TrimSpace(dataRow.GetData(wechatPayTransactionDescriptionColumnName))
	}

	if p.hasOriginalColumn(wechatPayTransactionTimeColumnName) {
		data[datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TIME] = dataRow.GetData(wechatPayTransactionTimeColumnName)
	}

	if p.hasOriginalColumn(wechatPayTransactionCategoryColumnName) {
		originalCategoryName := strings.TrimSpace(dataRow.GetData(wechatPayTransactionCategoryColumnName))
		data[datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY] = originalCategoryName

		mappedCategoryName, mappedSubCategoryName := mapWeChatTransactionCategory(strings.TrimSpace(transactionTypeValue), originalCategoryName, productNameValue, descriptionValue, statusName)

		if mappedSubCategoryName != "" {
			data[datatable.TRANSACTION_DATA_TABLE_CATEGORY] = mappedCategoryName
			data[datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY] = mappedSubCategoryName
		}
	}

	if p.hasOriginalColumn(wechatPayTransactionAmountColumnName) {
		amount, success := utils.ParseFirstConsecutiveNumber(dataRow.GetData(wechatPayTransactionAmountColumnName))

		if !success {
			log.Errorf(ctx, "[wechat_pay_transaction_data_row_parser.Parse] cannot parse amount \"%s\" of transaction in row \"%s\"", dataRow.GetData(wechatPayTransactionAmountColumnName), rowId)
			return nil, false, errs.ErrAmountInvalid
		}

		data[datatable.TRANSACTION_DATA_TABLE_AMOUNT] = amount
	}

	if descriptionValue != "" && descriptionValue != "/" {
		data[datatable.TRANSACTION_DATA_TABLE_DESCRIPTION] = descriptionValue
	} else if productNameValue != "" && productNameValue != "/" {
		data[datatable.TRANSACTION_DATA_TABLE_DESCRIPTION] = productNameValue
	} else {
		data[datatable.TRANSACTION_DATA_TABLE_DESCRIPTION] = ""
	}

	relatedAccountName := ""

	if p.hasOriginalColumn(wechatPayTransactionRelatedAccountColumnName) {
		relatedAccountName = dataRow.GetData(wechatPayTransactionRelatedAccountColumnName)
	}

	locale := user.Language

	if locale == "" {
		locale = ctx.GetClientLocale()
	}

	localeTextItems := locales.GetLocaleTextItems(locale)

	if p.hasOriginalColumn(wechatPayTransactionTypeColumnName) {
		data[datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TYPE] = dataRow.GetData(wechatPayTransactionTypeColumnName)

		if dataRow.GetData(wechatPayTransactionTypeColumnName) == wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_INCOME] {
			if relatedAccountName == "" || relatedAccountName == "/" {
				data[datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME] = localeTextItems.DataConverterTextItems.WeChatWallet
				data[datatable.TRANSACTION_DATA_TABLE_RELATED_ACCOUNT_NAME] = ""
			} else {
				data[datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME] = relatedAccountName
			}
		} else if dataRow.GetData(wechatPayTransactionTypeColumnName) == wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_TRANSFER] {
			if data[datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY] == wechatPayTransactionDataCategoryTransferToWeChatWallet {
				data[datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME] = relatedAccountName
				data[datatable.TRANSACTION_DATA_TABLE_RELATED_ACCOUNT_NAME] = localeTextItems.DataConverterTextItems.WeChatWallet
			} else if data[datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY] == wechatPayTransactionDataCategoryTransferFromWeChatWallet {
				data[datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME] = localeTextItems.DataConverterTextItems.WeChatWallet
				data[datatable.TRANSACTION_DATA_TABLE_RELATED_ACCOUNT_NAME] = relatedAccountName
			} else if data[datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY] == wechatPayTransactionDataCategoryCreditCardRepayment {
				data[datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME] = relatedAccountName
				data[datatable.TRANSACTION_DATA_TABLE_RELATED_ACCOUNT_NAME] = ""
			} else {
				log.Warnf(ctx, "[wechat_pay_transaction_data_row_parser.Parse] skip parsing transaction in row \"%s\", because unknown transfer transaction category \"%s\"", rowId, data[datatable.TRANSACTION_DATA_TABLE_SUB_CATEGORY])
				return nil, false, nil
			}
		} else {
			data[datatable.TRANSACTION_DATA_TABLE_ACCOUNT_NAME] = relatedAccountName
			data[datatable.TRANSACTION_DATA_TABLE_RELATED_ACCOUNT_NAME] = ""
		}
	}

	if data[datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TYPE] == wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_INCOME] && statusName != "" {
		if strings.Index(statusName, wechatPayTransactionDataStatusRefundName) >= 0 {
			amount, err := utils.ParseAmount(data[datatable.TRANSACTION_DATA_TABLE_AMOUNT])

			if err == nil {
				data[datatable.TRANSACTION_DATA_TABLE_TRANSACTION_TYPE] = wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_EXPENSE]
				data[datatable.TRANSACTION_DATA_TABLE_AMOUNT] = utils.FormatAmount(-amount)
			}
		}
	}

	return data, true, nil
}

func mapWeChatTransactionCategory(transactionTypeName string, originalCategoryName string, productName string, description string, statusName string) (string, string) {
	if originalCategoryName == "" && productName == "" && description == "" && statusName == "" {
		return "", ""
	}

	if isWeChatRedPacketTransaction(originalCategoryName) {
		return wechatPayTransactionDefaultCategoryName, wechatPayTransactionRedPacketMappedSubCategoryName
	}

	if isWeChatTopUpOrWithdrawTransaction(originalCategoryName) {
		return wechatPayTransactionDefaultCategoryName, wechatPayTransactionTopUpWithdrawMappedSubCategoryName
	}

	if isWeChatRefundTransaction(originalCategoryName, productName, description, statusName) {
		return wechatPayTransactionDefaultCategoryName, wechatPayTransactionRefundMappedSubCategoryName
	}

	if transactionTypeName != wechatPayTransactionTypeNameMapping[models.TRANSACTION_TYPE_TRANSFER] &&
		isWeChatQRCodeTransaction(originalCategoryName, productName, description) {
		return wechatPayTransactionDefaultCategoryName, wechatPayTransactionQRCodeMappedSubCategoryName
	}

	return "", ""
}

func isWeChatRefundTransaction(categoryName string, productName string, description string, statusName string) bool {
	if statusName != "" && strings.Contains(statusName, wechatPayTransactionDataStatusRefundName) {
		return true
	}

	if matchWeChatRefundKeyword(categoryName) {
		return true
	}

	if matchWeChatRefundKeyword(productName) {
		return true
	}

	return matchWeChatRefundKeyword(description)
}

func matchWeChatRefundKeyword(value string) bool {
	if value == "" {
		return false
	}

	value = strings.TrimSpace(value)

	if strings.HasSuffix(value, wechatPayTransactionDataStatusRefundName) {
		return true
	}

	if strings.Contains(value, wechatPayTransactionCategoryRefundSuffix) {
		return true
	}

	if strings.Contains(value, wechatPayTransactionDataStatusRefundName+"(") || strings.Contains(value, wechatPayTransactionDataStatusRefundName+"\uFF08") {
		return true
	}

	return false
}

func isWeChatQRCodeTransaction(categoryName string, productName string, description string) bool {
	if matchWeChatQRCodeKeyword(categoryName) {
		return true
	}

	if matchWeChatQRCodeKeyword(productName) {
		return true
	}

	return matchWeChatQRCodeKeyword(description)
}

func matchWeChatQRCodeKeyword(value string) bool {
	if value == "" {
		return false
	}

	value = strings.TrimSpace(value)

	if strings.Contains(value, wechatPayTransactionCategoryQRCodeFullWidthIndicator) || strings.Contains(value, wechatPayTransactionCategoryQRCodeHalfWidthIndicator) {
		return true
	}

	if !strings.Contains(value, wechatPayTransactionCategoryQRCodeKeyword) {
		return false
	}

	if strings.Contains(value, "\u6536\u6b3e") || strings.Contains(value, "\u6536\u94b1") || strings.Contains(value, "\u4ed8\u6b3e") || strings.Contains(value, "\u652f\u4ed8") || strings.Contains(value, "\u6536\u4ed8\u6b3e") {
		return true
	}

	return strings.Contains(value, "\u626b\u7801")
}

func isWeChatRedPacketTransaction(categoryName string) bool {
	if categoryName == "" {
		return false
	}

	value := strings.TrimSpace(categoryName)

	if value == "\u5fae\u4fe1\u7ea2\u5305" {
		return true
	}

	return strings.HasPrefix(value, "\u5fae\u4fe1\u7ea2\u5305")
}

func isWeChatTopUpOrWithdrawTransaction(categoryName string) bool {
	if categoryName == "" {
		return false
	}

	value := strings.TrimSpace(categoryName)

	if strings.HasPrefix(value, "\u96f6\u94b1\u5145\u503c") {
		return true
	}

	if strings.HasPrefix(value, "\u96f6\u94b1\u63d0\u73b0") {
		return true
	}

	return strings.HasPrefix(value, "\u96f6\u94b1\u4f53\u73b0")
}

func (p *weChatPayTransactionDataRowParser) hasOriginalColumn(columnName string) bool {
	_, exists := p.existedOriginalDataColumns[columnName]
	return exists
}

// createWeChatPayTransactionDataRowParser returns wechat pay transaction data row parser
func createWeChatPayTransactionDataRowParser(headerColumnNames []string) datatable.CommonTransactionDataRowParser {
	existedOriginalDataColumns := make(map[string]bool, len(headerColumnNames))

	for i := 0; i < len(headerColumnNames); i++ {
		existedOriginalDataColumns[headerColumnNames[i]] = true
	}

	return &weChatPayTransactionDataRowParser{
		existedOriginalDataColumns: existedOriginalDataColumns,
	}
}
