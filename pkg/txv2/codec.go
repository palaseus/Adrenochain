package txv2

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

// Tx is one Native V2 transaction. Encoding and the transaction identifier
// are the same bytes. The identifier covers the network id and every witness.
type Tx struct {
	Network  [DigestLen]byte
	LockTime uint64
	Fee      uint64
	Inputs   []Input
	Outputs  []Output
}

// Input spends one previous output. The witness is committed in the
// transaction identifier and omitted from the signature preimage.
type Input struct {
	Prev     [DigestLen]byte
	Index    uint32
	Sequence uint32
	Witness  Witness
}

// Output is one typed result. Data outputs are not spendable.
type Output struct {
	Type   uint16
	Value  uint64
	Body   []byte
	Digest [DigestLen]byte
}

// Witness is the authorization attached to one input.
type Witness struct {
	Type uint16
	Body []byte
}

// Resources is deterministic integer accounting. It is not a throughput
// measurement and it is not an activated limit.
type Resources struct {
	Bytes        int
	Inputs       int
	Outputs      int
	WitnessBytes int
	DataBytes    int
	SigOps       int
}

// Marshal encodes tx. Parse(Marshal(tx)) returns the same fields.
func Marshal(tx *Tx) ([]byte, error) {
	if tx == nil {
		return nil, ErrMalformed
	}
	if len(tx.Inputs) == 0 || len(tx.Inputs) > MaxInputs || len(tx.Outputs) == 0 || len(tx.Outputs) > MaxOutputs {
		return nil, ErrMalformed
	}
	if err := duplicateInputs(tx.Inputs); err != nil {
		return nil, err
	}
	buf := make([]byte, 0, 256)
	buf = appendU64(buf, uint64(len(Domain)))
	buf = append(buf, Domain...)
	buf = appendU32(buf, Version)
	buf = append(buf, tx.Network[:]...)
	buf = appendU64(buf, tx.LockTime)
	buf = appendU64(buf, tx.Fee)
	buf = appendU32(buf, uint32(len(tx.Inputs)))
	for i := range tx.Inputs {
		var err error
		buf, err = appendInput(buf, &tx.Inputs[i])
		if err != nil {
			return nil, err
		}
	}
	buf = appendU32(buf, uint32(len(tx.Outputs)))
	var sum uint64
	for i := range tx.Outputs {
		var err error
		buf, err = appendOutput(buf, &tx.Outputs[i])
		if err != nil {
			return nil, err
		}
		if tx.Outputs[i].Type == OutData {
			continue
		}
		if sum > math.MaxUint64-tx.Outputs[i].Value {
			return nil, ErrMoney
		}
		sum += tx.Outputs[i].Value
	}
	if len(buf) > MaxTxBytes {
		return nil, ErrMalformed
	}
	return buf, nil
}

// Parse decodes a V2 transaction. The input length is rejected before the
// input slice is allocated. Trailing bytes are rejected.
func Parse(in []byte) (*Tx, error) {
	if len(in) == 0 || len(in) > MaxTxBytes {
		return nil, ErrMalformed
	}
	c := cursor{b: in}
	dlen, err := c.u64()
	if err != nil || dlen != uint64(len(Domain)) {
		return nil, ErrMalformed
	}
	dom, err := c.take(len(Domain))
	if err != nil || string(dom) != Domain {
		return nil, ErrMalformed
	}
	version, err := c.u32()
	if err != nil {
		return nil, err
	}
	if version != Version {
		return nil, ErrUnsupported
	}
	net, err := c.take(DigestLen)
	if err != nil {
		return nil, err
	}
	tx := &Tx{}
	copy(tx.Network[:], net)
	tx.LockTime, err = c.u64()
	if err != nil {
		return nil, err
	}
	tx.Fee, err = c.u64()
	if err != nil {
		return nil, err
	}
	nIn, err := c.u32()
	if err != nil {
		return nil, err
	}
	if nIn == 0 || nIn > MaxInputs {
		return nil, ErrMalformed
	}
	tx.Inputs = make([]Input, nIn)
	for i := uint32(0); i < nIn; i++ {
		tx.Inputs[i], err = c.input()
		if err != nil {
			return nil, err
		}
	}
	if err := duplicateInputs(tx.Inputs); err != nil {
		return nil, err
	}
	nOut, err := c.u32()
	if err != nil {
		return nil, err
	}
	if nOut == 0 || nOut > MaxOutputs {
		return nil, ErrMalformed
	}
	tx.Outputs = make([]Output, nOut)
	var sum uint64
	for i := uint32(0); i < nOut; i++ {
		tx.Outputs[i], err = c.output()
		if err != nil {
			return nil, err
		}
		if tx.Outputs[i].Type == OutData {
			continue
		}
		if sum > math.MaxUint64-tx.Outputs[i].Value {
			return nil, ErrMoney
		}
		sum += tx.Outputs[i].Value
	}
	if c.i != len(c.b) {
		return nil, ErrMalformed
	}
	return tx, nil
}

// ID is SHA-256 of the canonical encoding.
func ID(tx *Tx) ([DigestLen]byte, error) {
	raw, err := Marshal(tx)
	if err != nil {
		return [DigestLen]byte{}, err
	}
	return sha256.Sum256(raw), nil
}

// Sighash is the digest an authorization signature covers for one input.
// Witnesses are omitted. network must equal the transaction's network id.
func Sighash(tx *Tx, index int, network []byte) ([DigestLen]byte, error) {
	if tx == nil || len(network) != DigestLen || index < 0 || index >= len(tx.Inputs) {
		return [DigestLen]byte{}, ErrMalformed
	}
	var net [DigestLen]byte
	copy(net[:], network)
	if net != tx.Network {
		return [DigestLen]byte{}, ErrAuth
	}
	buf := make([]byte, 0, 256)
	buf = appendU64(buf, uint64(len(SighashDomain)))
	buf = append(buf, SighashDomain...)
	buf = appendU32(buf, SighashFormat)
	buf = appendU32(buf, SighashAll)
	buf = append(buf, network...)
	buf = appendU32(buf, Version)
	buf = appendU64(buf, tx.LockTime)
	buf = appendU64(buf, tx.Fee)
	buf = appendU32(buf, uint32(index))
	buf = appendU32(buf, uint32(len(tx.Inputs)))
	for i := range tx.Inputs {
		in := &tx.Inputs[i]
		buf = append(buf, in.Prev[:]...)
		buf = appendU32(buf, in.Index)
		buf = appendU32(buf, in.Sequence)
	}
	buf = appendU32(buf, uint32(len(tx.Outputs)))
	for i := range tx.Outputs {
		var err error
		buf, err = appendOutput(buf, &tx.Outputs[i])
		if err != nil {
			return [DigestLen]byte{}, err
		}
	}
	return sha256.Sum256(buf), nil
}

// CheckSpend pairs an output type with the only witness type that may spend it.
// Data outputs and the reserved proof type cannot be spent.
func CheckSpend(outputType, witnessType uint16) error {
	switch outputType {
	case OutLegacy:
		if witnessType != WitLegacy {
			return ErrAuth
		}
	case OutMLDSA:
		if witnessType != WitMLDSA {
			return ErrAuth
		}
	case OutHybrid:
		if witnessType != WitHybrid {
			return ErrAuth
		}
	case OutData, OutProof:
		return ErrUnsupported
	default:
		return ErrUnsupported
	}
	return nil
}

// Conservation applies the existing native value rule when input values are known.
// actual = sum(inputs) - sum(spendable outputs). actual must be at least the
// declared fee and at most half the input sum. Data outputs contribute nothing.
func Conservation(inputValues []uint64, tx *Tx) error {
	if tx == nil || len(inputValues) != len(tx.Inputs) || len(inputValues) == 0 {
		return ErrMalformed
	}
	var inSum uint64
	for _, v := range inputValues {
		if inSum > math.MaxUint64-v {
			return ErrMoney
		}
		inSum += v
	}
	var outSum uint64
	for i := range tx.Outputs {
		if tx.Outputs[i].Type == OutData {
			if tx.Outputs[i].Value != 0 {
				return ErrMoney
			}
			continue
		}
		if outSum > math.MaxUint64-tx.Outputs[i].Value {
			return ErrMoney
		}
		outSum += tx.Outputs[i].Value
	}
	if outSum > inSum {
		return ErrMoney
	}
	actual := inSum - outSum
	if actual < tx.Fee || actual > inSum/2 {
		return ErrMoney
	}
	return nil
}

// Account counts bytes and signature operations. Hybrid inputs count as two
// signature operations. Proof witnesses are rejected before they can be counted.
func Account(raw []byte, tx *Tx) (Resources, error) {
	if tx == nil || len(raw) == 0 || len(raw) > MaxTxBytes {
		return Resources{}, ErrMalformed
	}
	r := Resources{Bytes: len(raw), Inputs: len(tx.Inputs), Outputs: len(tx.Outputs)}
	for i := range tx.Inputs {
		r.WitnessBytes += len(tx.Inputs[i].Witness.Body) + 2
		switch tx.Inputs[i].Witness.Type {
		case WitLegacy, WitMLDSA:
			r.SigOps++
		case WitHybrid:
			r.SigOps += 2
		default:
			return Resources{}, ErrUnsupported
		}
	}
	for i := range tx.Outputs {
		if tx.Outputs[i].Type == OutData {
			r.DataBytes += DigestLen
		}
	}
	return r, nil
}

// DraftNetworkID is a label for a future separated network. It is not a
// genesis block and it is not the frozen devnet NetworkDigest.
func DraftNetworkID() [DigestLen]byte {
	h := sha256.New()
	_, _ = h.Write([]byte("ADRENOCHAIN_NETWORK_V2"))
	_, _ = h.Write([]byte(NetworkLabel))
	var out [DigestLen]byte
	copy(out[:], h.Sum(nil))
	return out
}

func appendInput(buf []byte, in *Input) ([]byte, error) {
	body, err := witnessBody(in.Witness.Type, in.Witness.Body)
	if err != nil {
		return nil, err
	}
	buf = append(buf, in.Prev[:]...)
	buf = appendU32(buf, in.Index)
	buf = appendU32(buf, in.Sequence)
	buf = appendU16(buf, in.Witness.Type)
	buf = append(buf, body...)
	return buf, nil
}

func appendOutput(buf []byte, out *Output) ([]byte, error) {
	return writeOutput(buf, out, true)
}

// writeOutput encodes one output. enforceDust is the spend rule used by
// Marshal and sighash. Intent identifiers pass false so a below-dust
// coinbase still has a stable outpoint. The byte layout does not change.
func writeOutput(buf []byte, out *Output, enforceDust bool) ([]byte, error) {
	if out == nil {
		return nil, ErrMalformed
	}
	switch out.Type {
	case OutLegacy:
		if len(out.Body) != LegacyScriptLen {
			return nil, ErrMalformed
		}
		if enforceDust && out.Value < Dust {
			return nil, ErrMoney
		}
		buf = appendU16(buf, out.Type)
		buf = appendU64(buf, out.Value)
		return append(buf, out.Body...), nil
	case OutData:
		if out.Value != 0 || len(out.Body) != DigestLen {
			return nil, ErrMoney
		}
		buf = appendU16(buf, out.Type)
		buf = appendU64(buf, out.Value)
		return append(buf, out.Body...), nil
	case OutMLDSA, OutHybrid:
		if len(out.Body) != DigestLen {
			return nil, ErrMalformed
		}
		if enforceDust && out.Value < Dust {
			return nil, ErrMoney
		}
		buf = appendU16(buf, out.Type)
		buf = appendU64(buf, out.Value)
		return append(buf, out.Body...), nil
	case OutProof:
		return nil, ErrUnsupported
	default:
		return nil, ErrUnsupported
	}
}

func witnessBody(kind uint16, body []byte) ([]byte, error) {
	switch kind {
	case WitLegacy:
		if len(body) != LegacyWitLen {
			return nil, ErrMalformed
		}
		return body, nil
	case WitMLDSA:
		if err := parseMLDSA(body); err != nil {
			return nil, err
		}
		return body, nil
	case WitHybrid:
		if err := parseHybrid(body); err != nil {
			return nil, err
		}
		return body, nil
	case WitProof:
		return nil, ErrUnsupported
	default:
		return nil, ErrUnsupported
	}
}

func parseMLDSA(body []byte) error {
	c := cursor{b: body}
	if err := c.descHeader(SuiteMLDSA, 1); err != nil {
		return err
	}
	if err := c.key(AlgMLDSA65, MLDSAPubLen); err != nil {
		return err
	}
	if err := c.sigHeader(1); err != nil {
		return err
	}
	if err := c.sig(AlgMLDSA65, MLDSASigLen); err != nil {
		return err
	}
	if c.i != len(c.b) {
		return ErrMalformed
	}
	return nil
}

func parseHybrid(body []byte) error {
	c := cursor{b: body}
	if err := c.descHeader(SuiteHybrid, 2); err != nil {
		return err
	}
	if err := c.key(AlgSecp256k1, SecpPubLen); err != nil {
		return err
	}
	if err := c.key(AlgMLDSA65, MLDSAPubLen); err != nil {
		return err
	}
	if err := c.sigHeader(2); err != nil {
		return err
	}
	if err := c.sig(AlgSecp256k1, SecpSigLen); err != nil {
		return err
	}
	if err := c.sig(AlgMLDSA65, MLDSASigLen); err != nil {
		return err
	}
	if c.i != len(c.b) {
		return ErrMalformed
	}
	return nil
}

func (c *cursor) descHeader(suite, count uint16) error {
	ver, err := c.u32()
	if err != nil {
		return err
	}
	if ver != 1 {
		return ErrUnsupported
	}
	got, err := c.u16()
	if err != nil {
		return err
	}
	if got != suite {
		return ErrAuth
	}
	n, err := c.u16()
	if err != nil {
		return err
	}
	if n != count {
		return ErrAuth
	}
	return nil
}

func (c *cursor) key(alg uint16, size int) error {
	got, err := c.u16()
	if err != nil {
		return err
	}
	if got != alg {
		return ErrUnsupported
	}
	n, err := c.u16()
	if err != nil {
		return err
	}
	if int(n) != size {
		return ErrMalformed
	}
	_, err = c.take(size)
	return err
}

func (c *cursor) sigHeader(count uint16) error {
	n, err := c.u16()
	if err != nil {
		return err
	}
	if n != count {
		return ErrAuth
	}
	return nil
}

func (c *cursor) sig(alg uint16, size int) error {
	return c.key(alg, size)
}

func appendU16(buf []byte, v uint16) []byte {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return append(buf, b[:]...)
}

func appendU32(buf []byte, v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return append(buf, b[:]...)
}

func appendU64(buf []byte, v uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return append(buf, b[:]...)
}

func duplicateInputs(in []Input) error {
	seen := make(map[[DigestLen + 4]byte]struct{}, len(in))
	for i := range in {
		var key [DigestLen + 4]byte
		copy(key[:DigestLen], in[i].Prev[:])
		binary.BigEndian.PutUint32(key[DigestLen:], in[i].Index)
		if _, ok := seen[key]; ok {
			return ErrMalformed
		}
		seen[key] = struct{}{}
	}
	return nil
}

type cursor struct {
	b []byte
	i int
}

func (c *cursor) take(n int) ([]byte, error) {
	if n < 0 || c.i > len(c.b) || n > len(c.b)-c.i {
		return nil, ErrMalformed
	}
	out := c.b[c.i : c.i+n]
	c.i += n
	return out, nil
}

func (c *cursor) u16() (uint16, error) {
	b, err := c.take(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

func (c *cursor) u32() (uint32, error) {
	b, err := c.take(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func (c *cursor) u64() (uint64, error) {
	b, err := c.take(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}

func (c *cursor) output() (Output, error) {
	var out Output
	var err error
	out.Type, err = c.u16()
	if err != nil {
		return out, err
	}
	out.Value, err = c.u64()
	if err != nil {
		return out, err
	}
	switch out.Type {
	case OutLegacy:
		body, err := c.take(LegacyScriptLen)
		if err != nil {
			return out, err
		}
		if out.Value < Dust {
			return out, ErrMoney
		}
		out.Body = append([]byte(nil), body...)
	case OutData:
		body, err := c.take(DigestLen)
		if err != nil {
			return out, err
		}
		if out.Value != 0 {
			return out, ErrMoney
		}
		out.Body = append([]byte(nil), body...)
		copy(out.Digest[:], body)
	case OutMLDSA, OutHybrid:
		body, err := c.take(DigestLen)
		if err != nil {
			return out, err
		}
		if out.Value < Dust {
			return out, ErrMoney
		}
		out.Body = append([]byte(nil), body...)
		copy(out.Digest[:], body)
	case OutProof:
		return out, ErrUnsupported
	default:
		return out, ErrUnsupported
	}
	return out, nil
}

func (c *cursor) input() (Input, error) {
	var in Input
	prev, err := c.take(DigestLen)
	if err != nil {
		return in, err
	}
	copy(in.Prev[:], prev)
	in.Index, err = c.u32()
	if err != nil {
		return in, err
	}
	in.Sequence, err = c.u32()
	if err != nil {
		return in, err
	}
	in.Witness.Type, err = c.u16()
	if err != nil {
		return in, err
	}
	body, err := c.witness(in.Witness.Type)
	if err != nil {
		return in, err
	}
	in.Witness.Body = append([]byte(nil), body...)
	return in, nil
}

func (c *cursor) witness(kind uint16) ([]byte, error) {
	start := c.i
	switch kind {
	case WitLegacy:
		if _, err := c.take(LegacyWitLen); err != nil {
			return nil, err
		}
	case WitMLDSA:
		if err := c.descHeader(SuiteMLDSA, 1); err != nil {
			return nil, err
		}
		if err := c.key(AlgMLDSA65, MLDSAPubLen); err != nil {
			return nil, err
		}
		if err := c.sigHeader(1); err != nil {
			return nil, err
		}
		if err := c.sig(AlgMLDSA65, MLDSASigLen); err != nil {
			return nil, err
		}
	case WitHybrid:
		if err := c.descHeader(SuiteHybrid, 2); err != nil {
			return nil, err
		}
		if err := c.key(AlgSecp256k1, SecpPubLen); err != nil {
			return nil, err
		}
		if err := c.key(AlgMLDSA65, MLDSAPubLen); err != nil {
			return nil, err
		}
		if err := c.sigHeader(2); err != nil {
			return nil, err
		}
		if err := c.sig(AlgSecp256k1, SecpSigLen); err != nil {
			return nil, err
		}
		if err := c.sig(AlgMLDSA65, MLDSASigLen); err != nil {
			return nil, err
		}
	case WitProof:
		return nil, ErrUnsupported
	default:
		return nil, ErrUnsupported
	}
	return c.b[start:c.i], nil
}
