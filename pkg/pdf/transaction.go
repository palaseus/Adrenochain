package pdf

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
)

// PDF commitment domain and version. Version 1 is length-prefixed and does not
// include its own output. It is not a consensus rule of the native chain.
const (
	pdfCommitmentDomain  = "ADRENOCHAIN_PDF_COMMITMENT_V1"
	pdfCommitmentVersion = uint32(1)
)

// PDFTransaction is an experimental document commitment carried beside a base transaction.
// The embedded Transaction.Hash is the base transaction identifier from CalculateHash.
// Commitment is the document commitment. Neither field is a block-inclusion proof.
type PDFTransaction struct {
	*block.Transaction           // Base transaction. Its Hash is not the document commitment.
	Commitment         []byte    // Document commitment. Independent of Transaction.Hash.
	DocumentHash       []byte    // SHA256 hash of the PDF content
	DocumentSize       uint64    // Size of the PDF in bytes
	DocumentType       string    // MIME type (e.g., "application/pdf")
	DocumentName       string    // Original filename
	UploadTimestamp    time.Time // Local clock at construction. Not a consensus timestamp.
	ContentHash        []byte    // Hash of the actual PDF content
	Metadata           PDFMetadata
	Signature          []byte // Not part of the commitment and not verified here.
	PublicKey          []byte // Not part of the commitment and not verified here.
}

// PDFMetadata contains additional information about the PDF document
type PDFMetadata struct {
	Title        string            `json:"title,omitempty"`
	Author       string            `json:"author,omitempty"`
	Subject      string            `json:"subject,omitempty"`
	Keywords     []string          `json:"keywords,omitempty"`
	PageCount    uint32            `json:"page_count,omitempty"`
	FileSize     uint64            `json:"file_size"`
	UploaderID   string            `json:"uploader_id"`
	Tags         []string          `json:"tags,omitempty"`
	Description  string            `json:"description,omitempty"`
	CustomFields map[string]string `json:"custom_fields,omitempty"`
}

// NewPDFTransaction creates a new PDF transaction
func NewPDFTransaction(
	documentContent []byte,
	documentName string,
	uploaderID string,
	metadata PDFMetadata,
	inputs []*block.TxInput,
	outputs []*block.TxOutput,
	fee uint64,
) *PDFTransaction {

	// Calculate document hash
	documentHash := sha256.Sum256(documentContent)

	// Create the base transaction
	baseTx := block.NewTransaction(inputs, outputs, fee)

	// Create PDF transaction
	pdfTx := &PDFTransaction{
		Transaction:     baseTx,
		DocumentHash:    documentHash[:],
		DocumentSize:    uint64(len(documentContent)),
		DocumentType:    "application/pdf",
		DocumentName:    documentName,
		UploadTimestamp: time.Now().UTC(),
		ContentHash:     documentHash[:],
		Metadata:        metadata,
		PublicKey:       nil, // Will be set when signing
	}

	// Update metadata with calculated values
	pdfTx.Metadata.FileSize = pdfTx.DocumentSize
	pdfTx.Metadata.UploaderID = uploaderID

	// The base transaction hash stays the identifier from CalculateHash.
	// The document commitment is a separate value and does not read that field.
	pdfTx.Commitment = pdfTx.CalculatePDFHash()

	return pdfTx
}

// CalculatePDFHash returns the versioned document commitment.
// The preimage omits Commitment and Transaction.Hash, so recomputation is stable
// after those fields are stored. Variable-length values are length-prefixed.
// CustomFields are sorted by key. Keyword and tag order is significant.
// Signature and PublicKey are outside the preimage.
func (pt *PDFTransaction) CalculatePDFHash() []byte {
	data := append([]byte{}, pdfCommitmentDomain...)
	data = appendU32(data, pdfCommitmentVersion)
	data = appendLenBytes(data, pt.DocumentHash)
	data = appendU64(data, pt.DocumentSize)
	data = appendStr(data, pt.DocumentType)
	data = appendStr(data, pt.DocumentName)
	var nanos uint64
	if !pt.UploadTimestamp.IsZero() && pt.UploadTimestamp.UnixNano() > 0 {
		nanos = uint64(pt.UploadTimestamp.UnixNano())
	}
	data = appendU64(data, nanos)
	data = appendLenBytes(data, pt.ContentHash)
	data = append(data, canonicalBaseTransaction(pt.Transaction)...)
	data = append(data, canonicalPDFMetadata(pt.Metadata)...)
	sum := sha256.Sum256(data)
	return sum[:]
}

func canonicalBaseTransaction(tx *block.Transaction) []byte {
	if tx == nil {
		return appendU32(nil, 0)
	}
	data := appendU32(nil, tx.Version)
	data = appendU64(data, tx.Fee)
	data = appendU64(data, tx.LockTime)
	data = appendU32(data, uint32(len(tx.Inputs)))
	for _, input := range tx.Inputs {
		if input == nil {
			data = append(data, 0)
			continue
		}
		data = append(data, 1)
		data = appendLenBytes(data, input.PrevTxHash)
		data = appendU32(data, input.PrevTxIndex)
		data = appendLenBytes(data, input.ScriptSig)
		data = appendU32(data, input.Sequence)
	}
	data = appendU32(data, uint32(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		if output == nil {
			data = append(data, 0)
			continue
		}
		data = append(data, 1)
		data = appendU64(data, output.Value)
		data = appendLenBytes(data, output.ScriptPubKey)
	}
	return data
}

func canonicalPDFMetadata(metadata PDFMetadata) []byte {
	data := appendStr(nil, metadata.Title)
	data = appendStr(data, metadata.Author)
	data = appendStr(data, metadata.Subject)
	data = appendStr(data, metadata.Description)
	data = appendU32(data, metadata.PageCount)
	data = appendU64(data, metadata.FileSize)
	data = appendStr(data, metadata.UploaderID)
	data = appendStringList(data, metadata.Keywords)
	data = appendStringList(data, metadata.Tags)
	keys := make([]string, 0, len(metadata.CustomFields))
	for key := range metadata.CustomFields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	data = appendU32(data, uint32(len(keys)))
	for _, key := range keys {
		data = appendStr(data, key)
		data = appendStr(data, metadata.CustomFields[key])
	}
	return data
}

func appendStringList(dst []byte, values []string) []byte {
	dst = appendU32(dst, uint32(len(values)))
	for _, value := range values {
		dst = appendStr(dst, value)
	}
	return dst
}

func appendU32(dst []byte, value uint32) []byte {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], value)
	return append(dst, buf[:]...)
}

func appendU64(dst []byte, value uint64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], value)
	return append(dst, buf[:]...)
}

func appendStr(dst []byte, value string) []byte {
	return appendLenBytes(dst, []byte(value))
}

func appendLenBytes(dst, raw []byte) []byte {
	dst = appendU64(dst, uint64(len(raw)))
	return append(dst, raw...)
}

// VerifyDocumentIntegrity verifies that the document content matches the stored hash
func (pt *PDFTransaction) VerifyDocumentIntegrity(documentContent []byte) bool {
	calculatedHash := sha256.Sum256(documentContent)
	return bytes.Equal(calculatedHash[:], pt.ContentHash)
}

// GetDocumentID returns a unique identifier for the document
func (pt *PDFTransaction) GetDocumentID() string {
	return hex.EncodeToString(pt.DocumentHash)
}

// GetUploadTimestamp returns the upload timestamp as a formatted string
func (pt *PDFTransaction) GetUploadTimestamp() string {
	return pt.UploadTimestamp.Format(time.RFC3339)
}

// GetDocumentInfo returns a summary of document information
func (pt *PDFTransaction) GetDocumentInfo() map[string]interface{} {
	return map[string]interface{}{
		"document_id":      pt.GetDocumentID(),
		"document_name":    pt.DocumentName,
		"document_size":    pt.DocumentSize,
		"document_type":    pt.DocumentType,
		"upload_timestamp": pt.GetUploadTimestamp(),
		"content_hash":     hex.EncodeToString(pt.ContentHash),
		"metadata":         pt.Metadata,
		"transaction_hash": hex.EncodeToString(pt.Hash),
		"commitment":       hex.EncodeToString(pt.Commitment),
		"timestamp_source": "local_clock",
	}
}

// IsValid checks if the PDF transaction is valid
func (pt *PDFTransaction) IsValid() error {
	if pt.DocumentHash == nil || len(pt.DocumentHash) == 0 {
		return fmt.Errorf("document hash is required")
	}

	if pt.DocumentSize == 0 {
		return fmt.Errorf("document size must be greater than 0")
	}

	if pt.DocumentName == "" {
		return fmt.Errorf("document name is required")
	}

	if pt.ContentHash == nil || len(pt.ContentHash) == 0 {
		return fmt.Errorf("content hash is required")
	}

	if pt.UploadTimestamp.IsZero() {
		return fmt.Errorf("upload timestamp is required")
	}

	if pt.Transaction == nil {
		return fmt.Errorf("base transaction is required")
	}
	if pt.UploadTimestamp.UnixNano() < 0 {
		return fmt.Errorf("upload timestamp is before the unix epoch")
	}
	if len(pt.Commitment) != sha256.Size {
		return fmt.Errorf("pdf commitment is required")
	}
	if !bytes.Equal(pt.Transaction.Hash, pt.Transaction.CalculateHash()) {
		return fmt.Errorf("base transaction hash mismatch")
	}
	if !bytes.Equal(pt.Commitment, pt.CalculatePDFHash()) {
		return fmt.Errorf("pdf commitment mismatch")
	}

	return nil
}

// SerializePDF serializes the PDF transaction for storage
func (pt *PDFTransaction) SerializePDF() ([]byte, error) {
	if err := pt.IsValid(); err != nil {
		return nil, fmt.Errorf("invalid PDF transaction: %w", err)
	}

	// Serialize base transaction first
	baseTxData, err := pt.Transaction.Serialize()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize base transaction: %w", err)
	}

	// Create PDF-specific data structure
	pdfData := struct {
		BaseTransaction []byte      `json:"base_transaction"`
		DocumentHash    string      `json:"document_hash"`
		DocumentSize    uint64      `json:"document_size"`
		DocumentType    string      `json:"document_type"`
		DocumentName    string      `json:"document_name"`
		UploadTimestamp string      `json:"upload_timestamp"`
		ContentHash     string      `json:"content_hash"`
		Metadata        PDFMetadata `json:"metadata"`
		Signature       string      `json:"signature,omitempty"`
		PublicKey       string      `json:"public_key,omitempty"`
		Commitment      string      `json:"commitment"`
	}{
		BaseTransaction: baseTxData,
		DocumentHash:    hex.EncodeToString(pt.DocumentHash),
		DocumentSize:    pt.DocumentSize,
		DocumentType:    pt.DocumentType,
		DocumentName:    pt.DocumentName,
		UploadTimestamp: pt.UploadTimestamp.Format(time.RFC3339Nano),
		ContentHash:     hex.EncodeToString(pt.ContentHash),
		Metadata:        pt.Metadata,
		Signature:       hex.EncodeToString(pt.Signature),
		PublicKey:       hex.EncodeToString(pt.PublicKey),
		Commitment:      hex.EncodeToString(pt.Commitment),
	}

	// Serialize to JSON
	data, err := json.Marshal(pdfData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal PDF transaction: %w", err)
	}

	return data, nil
}

// DeserializePDF deserializes a PDF transaction from storage
func DeserializePDF(data []byte) (*PDFTransaction, error) {
	var pdfData struct {
		BaseTransaction []byte      `json:"base_transaction"`
		DocumentHash    string      `json:"document_hash"`
		DocumentSize    uint64      `json:"document_size"`
		DocumentType    string      `json:"document_type"`
		DocumentName    string      `json:"document_name"`
		UploadTimestamp string      `json:"upload_timestamp"`
		ContentHash     string      `json:"content_hash"`
		Metadata        PDFMetadata `json:"metadata"`
		Signature       string      `json:"signature"`
		PublicKey       string      `json:"public_key"`
		Commitment      string      `json:"commitment"`
	}

	if err := json.Unmarshal(data, &pdfData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal PDF transaction: %w", err)
	}

	// Deserialize base transaction
	baseTx := &block.Transaction{}
	if err := baseTx.Deserialize(pdfData.BaseTransaction); err != nil {
		return nil, fmt.Errorf("failed to deserialize base transaction: %w", err)
	}

	// Parse document hash
	documentHash, err := hex.DecodeString(pdfData.DocumentHash)
	if err != nil {
		return nil, fmt.Errorf("invalid document hash: %w", err)
	}

	// Parse content hash
	contentHash, err := hex.DecodeString(pdfData.ContentHash)
	if err != nil {
		return nil, fmt.Errorf("invalid content hash: %w", err)
	}

	// Parse upload timestamp
	uploadTimestamp, err := time.Parse(time.RFC3339Nano, pdfData.UploadTimestamp)
	if err != nil {
		return nil, fmt.Errorf("invalid upload timestamp: %w", err)
	}

	// Parse signature
	var signature []byte
	if pdfData.Signature != "" {
		signature, err = hex.DecodeString(pdfData.Signature)
		if err != nil {
			return nil, fmt.Errorf("invalid signature: %w", err)
		}
	}

	// Parse public key
	var publicKey []byte
	if pdfData.PublicKey != "" {
		publicKey, err = hex.DecodeString(pdfData.PublicKey)
		if err != nil {
			return nil, fmt.Errorf("invalid public key: %w", err)
		}
	}

	commitment, err := hex.DecodeString(pdfData.Commitment)
	if err != nil {
		return nil, fmt.Errorf("invalid pdf commitment: %w", err)
	}

	// Create PDF transaction
	pdfTx := &PDFTransaction{
		Transaction:     baseTx,
		Commitment:      commitment,
		DocumentHash:    documentHash,
		DocumentSize:    pdfData.DocumentSize,
		DocumentType:    pdfData.DocumentType,
		DocumentName:    pdfData.DocumentName,
		UploadTimestamp: uploadTimestamp,
		ContentHash:     contentHash,
		Metadata:        pdfData.Metadata,
		Signature:       signature,
		PublicKey:       publicKey,
	}

	// Verify the transaction is valid
	if err := pdfTx.IsValid(); err != nil {
		return nil, fmt.Errorf("invalid PDF transaction: %w", err)
	}

	return pdfTx, nil
}
