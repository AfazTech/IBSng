package legacyutil

import (
	"errors"
	"math/big"
	"math/bits"
	"net/netip"
	"strconv"
	"strings"
)

var ErrAddress = errors.New("invalid or ambiguous legacy address")

// AddressObservation preserves historical interpretation separately from activation.
type AddressObservation struct {
	Prefix         netip.Prefix
	RequiresReview bool
}

// ParseLegacyAddress handles source-characterized IPy forms for import.
// It is not a live network authorization parser.
func ParseLegacyAddress(s string) (AddressObservation, error) {
	if len(s) == 0 || len(s) > 128 {
		return AddressObservation{}, ErrAddress
	}
	if first, last, ok := strings.Cut(s, "-"); ok {
		a, e := legacyAddr(first)
		b, f := legacyAddr(last)
		if e != nil || f != nil || !a.Is4() || !b.Is4() || a.Compare(b) > 0 {
			return AddressObservation{}, ErrAddress
		}
		delta := ipv4Number(b) - ipv4Number(a)
		// Legacy _count1Bits returns the bit length, rounding a range outward.
		p := netip.PrefixFrom(a, 32-bits.Len32(delta))
		if p.Masked() != p {
			return AddressObservation{}, ErrAddress
		}
		return AddressObservation{p, uint64(delta)+1 != uint64(1)<<uint(32-p.Bits())}, nil
	}
	host, mask, has := strings.Cut(s, "/")
	a, err := legacyAddr(host)
	if err != nil {
		return AddressObservation{}, err
	}
	size := a.BitLen()
	if has {
		if strings.Contains(mask, ".") {
			m, e := legacyAddr(mask)
			if e != nil || !m.Is4() || !a.Is4() {
				return AddressObservation{}, ErrAddress
			}
			n := ipv4Number(m)
			size = bits.OnesCount32(n)
			if n != ^uint32(0)<<uint(32-size) {
				return AddressObservation{}, ErrAddress
			}
		} else {
			size, err = strconv.Atoi(mask)
			if err != nil || size < 0 || size > a.BitLen() {
				return AddressObservation{}, ErrAddress
			}
		}
	}
	p := netip.PrefixFrom(a, size)
	if !p.IsValid() || p.Masked() != p {
		return AddressObservation{}, ErrAddress
	}
	return AddressObservation{Prefix: p}, nil
}

func ipv4Number(a netip.Addr) uint32 {
	v := a.As4()
	return uint32(v[0])<<24 | uint32(v[1])<<16 | uint32(v[2])<<8 | uint32(v[3])
}

func legacyAddr(s string) (netip.Addr, error) {
	if len(s) == 0 || len(s) > 128 || strings.ContainsAny(s, " \t\r\n%/") {
		return netip.Addr{}, ErrAddress
	}
	if strings.Contains(s, ":") {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return netip.Addr{}, ErrAddress
		}
		return a, nil
	}
	if strings.Contains(s, ".") || len(s) < 4 && decimalByte(s) {
		parts := strings.Split(s, ".")
		if len(parts) > 4 {
			return netip.Addr{}, ErrAddress
		}
		var a [4]byte
		for i, v := range parts {
			if !decimalByte(v) {
				return netip.Addr{}, ErrAddress
			}
			n, _ := strconv.ParseUint(v, 10, 8)
			a[i] = byte(n)
		}
		return netip.AddrFrom4(a), nil
	}
	base := 10
	force6 := false
	if strings.HasPrefix(s, "0x") {
		base = 16
		s = s[2:]
	} else if len(s) == 32 {
		base = 16
		force6 = true
	}
	if s == "" {
		return netip.Addr{}, ErrAddress
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || base == 16 && (c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F')) {
			return netip.Addr{}, ErrAddress
		}
	}
	n, ok := new(big.Int).SetString(s, base)
	if !ok || n.Sign() < 0 || n.BitLen() > 128 {
		return netip.Addr{}, ErrAddress
	}
	if n.BitLen() <= 32 && !force6 {
		var a [4]byte
		n.FillBytes(a[:])
		return netip.AddrFrom4(a), nil
	}
	var a [16]byte
	n.FillBytes(a[:])
	return netip.AddrFrom16(a), nil
}

func decimalByte(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	_, err := strconv.ParseUint(s, 10, 8)
	return err == nil
}

func (o AddressObservation) LegacyFormat() string {
	if !o.Prefix.IsValid() {
		return ""
	}
	return o.Prefix.Addr().StringExpanded() + "/" + strconv.Itoa(o.Prefix.Bits())
}

// ActivationPrefix blocks ambiguous conversions.
func (o AddressObservation) ActivationPrefix() (netip.Prefix, error) {
	if o.RequiresReview || !o.Prefix.IsValid() || o.Prefix.Masked() != o.Prefix {
		return netip.Prefix{}, ErrAddress
	}
	return o.Prefix, nil
}

func ContainsPrefix(network, item netip.Prefix) bool {
	return network.IsValid() && item.IsValid() && network.Addr().BitLen() == item.Addr().BitLen() && network.Bits() <= item.Bits() && network.Contains(item.Addr())
}

// EnumeratePrefix is bounded and retains network and broadcast addresses.
func EnumeratePrefix(p netip.Prefix, limit int) ([]netip.Addr, error) {
	if !p.IsValid() || p.Masked() != p || limit < 1 || limit > 1<<20 {
		return nil, ErrAddress
	}
	host := p.Addr().BitLen() - p.Bits()
	if host > 20 || 1<<uint(host) > limit {
		return nil, ErrAddress
	}
	out := make([]netip.Addr, 0, 1<<uint(host))
	a := p.Addr()
	for i := 0; i < cap(out); i++ {
		out = append(out, a)
		a = a.Next()
	}
	return out, nil
}
