package p167

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p166"
	"math"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var a, c, b, e int32
	a = 0
	for {
		if a != 1024 {
			*(*int32)(unsafe.Add(d, uint32(l2+a))) = l1
			a = a + 4
			continue
		}
		break
		break
	}
	c = l0
	b = l1 + -1
	for {
		if b == 0 {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
		*(*int32)(unsafe.Add(d, uint32(l2+e<<2))) = b
		c = c + 1
		b = b + -1
		continue
		break
	}
	return
}
func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d, e int32
	a = l2
a:
	if a == 0 {
		goto b
	}
	c = a + -1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1+-1+a))))
	if d != l3&255 {
		a = c
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	return
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	return
}
func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d int32
	if l2 == 0 {
		goto a
	}
	a = 0
b:
	if l2 == a {
		goto c
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1+a))))
	if c != l3&255 {
		goto d
	}
	d = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return
c:
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	return
a:
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	return
d:
	a = a + 1
	goto b
}
func Fn52(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, k, e, f, l, g, d, n, o, h, i int32
	var p int64
	j = m.G0
	b = j - 16
	m.G0 = b
	c = 0
	for {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
		if k != 0 {
			c = c + 1
			continue
		}
		break
		break
	}
	e = c + 0
	if l1 == 0 {
		i = e
	} else {
		f = 8
		l = m.G0
		g = 16
		d = l - g
		m.G0 = d
		Fn48(m, d+f, l0, e, l1)
		a = m.M
		p = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b+f))) = p
		m.G0 = d + g
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		if o&1 != 0 {
			h = n
		} else {
			h = e
		}
		i = h
	}
	m.G0 = b + 16
	return l0 + i
}
func Fn54(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, d, b, g, e int32
	a = 0
	for {
		f = int32(*(*uint8)(unsafe.Add(c, uint32(l1+a))))
		if f != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	d = a + 1
	if d == 0 {
	} else {
		b = 0
		for {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(l1+b))))
			*(*uint8)(unsafe.Add(c, uint32(l0+b))) = uint8(g)
			e = b + 1
			if uint32(e) < uint32(d) {
				b = e
				continue
			}
			break
			break
		}
	}
	return l0 + (a + 0)
}
func Fn55(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, f, i, d, e, j, g int32
	b = 0
	for {
		c = b + 1
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
		if h != 0 {
			b = c
			continue
		}
		break
		break
	}
	f = Fn84(m, b+17, 4)
	a = m.M
	if f == 0 {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		d = i
	} else {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(c)<<5 | 4
		d = f + 16
	}
	if d == 0 {
	} else {
		if c == 0 {
		} else {
			e = 0
			for {
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
				*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(j)
				g = e + 1
				if uint32(g) < uint32(c) {
					e = g
					continue
				}
				break
				break
			}
		}
	}
	return d
}
func Fn57(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, c, i, d, f, j, k, l, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = b + 8
	c = 0
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if i != 0 {
		c = c + 1
		goto a
	}
	d = c + 1
b:
	if d == 0 {
		goto c
	}
	f = d + -1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+d))))
	if j != l1&255 {
		d = f
		goto b
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e))) = f
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	if l&1 != 0 {
		goto e
	}
	g = 0
f:
	return g
c:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	g = l0 + n
	goto f
}
func Fn58(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, k, f, g, l, h, d, i, n, o, e int32
	var p int64
	j = m.G0
	b = j - 16
	m.G0 = b
	c = 0
	for {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
		if k != 0 {
			c = c + 1
			continue
		}
		break
		break
	}
	f = c + 0
	if l1 != 0 {
		g = 8
		l = m.G0
		h = 16
		d = l - h
		m.G0 = d
		Fn48(m, d+g, l0, f, l1)
		a = m.M
		p = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b+g))) = p
		m.G0 = d + h
		i = 0
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		if n&1 == i {
			e = i
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			e = l0 + o
		}
	} else {
		e = l0 + f
	}
	m.G0 = b + 16
	return e
}
func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var a, b, e, c, f, d int32
	if l0 == l1 {
		goto b
	}
	a = 0
c:
	b = int32(*(*uint8)(unsafe.Add(g, uint32(l0+a))))
	e = int32(*(*uint8)(unsafe.Add(g, uint32(l1+a))))
	if b != e {
		goto d
	}
	c = 0
	if b == c {
		d = c
		goto a
	}
	if uint32(l2) <= uint32(a) {
		d = c
		goto a
	}
	a = a + 1
	goto c
b:
	return 0
a:
	return d
d:
	if uint32(l2) <= uint32(a) {
		goto b
	}
	if uint32(b) < uint32(e) {
		goto e
	}
	f = 1
f:
	d = f
	goto a
e:
	f = -1
	goto f
}
func Fn65(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, b, c, e, h, i, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = f + d*l2
	c = f + d*l1
	e = d
	for {
		if e == 0 {
			break
		}
		h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
		g = 1
		b = b + g
		c = c + g
		e = e + -1
		continue
		break
	}
	return
}
func Fn90(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f int64
	var d, e, h, b, i, c, j, g int32
	f = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(f)>>32)) != 0 {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		return i
	}
	d = base.I32_wrap_i64(f)
	e = Fn84(m, d+16, 4)
	a = m.M
	if e == 0 {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		b = h
	} else {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(d)<<5 | 4
		b = e + 16
	}
	if b != 0 {
		c = 0
		for {
			if d == c {
				g = b
				break
			}
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(j)
			c = c + 1
			continue
			break
		}
	} else {
		g = 0
	}
	return g
}
func Fn192(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	*(*int32)(unsafe.Add(a, _consts[5])) = b
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	Fn25600(m, 82496848, 6)
	a = m.M
	return
}
func Fn210(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	*(*int32)(unsafe.Add(a, _consts[8])) = b
	*(*int32)(unsafe.Add(a, _consts[9])) = b
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	*(*int32)(unsafe.Add(a, _consts[11])) = b
	Fn25600(m, 82497664, 5)
	a = m.M
	return
}
func Fn213(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = b
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	*(*int32)(unsafe.Add(a, _consts[14])) = b
	*(*int32)(unsafe.Add(a, _consts[15])) = b
	*(*int32)(unsafe.Add(a, _consts[16])) = b
	*(*int32)(unsafe.Add(a, _consts[17])) = b
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	Fn25600(m, 82497696, 8)
	a = m.M
	return
}
func Fn234(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-4523) < 574) & base.B2i32(uint32(a+-4527) < uint32(b)) & (base.B2i32(uint32(a+-4571) < 4294967256) & base.B2i32(uint32(a+-4917) < 4294966952)) & (base.B2i32(uint32(a+-4937) < uint32(b)) & base.B2i32(uint32(a+-5093) < 4294967142))
}
func Fn343(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	*(*int32)(unsafe.Add(a, _consts[22])) = b
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	Fn25600(m, 82507536, 8)
	a = m.M
	return
}
func Fn359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 490622704156672
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1931(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 490626999123968
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1930(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn381(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int32)(unsafe.Add(a, _consts[33])) = b
	*(*int32)(unsafe.Add(a, _consts[34])) = b
	Fn25600(m, 82508160, 6)
	a = m.M
	return
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 240574003150848
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn232(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn519(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = b
	*(*int32)(unsafe.Add(a, _consts[36])) = b
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	Fn25600(m, 82516576, 4)
	a = m.M
	return
}
func Fn598(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int32)(unsafe.Add(a, _consts[43])) = b
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	Fn25600(m, 82520192, 7)
	a = m.M
	return
}
func Fn617(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	*(*int32)(unsafe.Add(a, _consts[47])) = b
	*(*int32)(unsafe.Add(a, _consts[48])) = b
	*(*int32)(unsafe.Add(a, _consts[49])) = b
	Fn25600(m, 82521760, 4)
	a = m.M
	return
}
func Fn634(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = b
	*(*int32)(unsafe.Add(a, _consts[51])) = b
	*(*int32)(unsafe.Add(a, _consts[52])) = b
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	Fn25600(m, 82523056, 4)
	a = m.M
	return
}
func Fn747(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = b
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	Fn25600(m, 82529280, 4)
	a = m.M
	return
}
func Fn1076(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(b)
	Fn25600(m, 82538832, 4)
	a = m.M
	return
}
func Fn1128(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(b)
	Fn25600(m, 82540124, 3)
	a = m.M
	return
}
func Fn1159(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(b)
	Fn25600(m, 82540644, 3)
	a = m.M
	return
}
func Fn1301(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	Fn25600(m, 82549216, 7)
	a = m.M
	return
}
func Fn1304(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	Fn25600(m, 82549520, 4)
	a = m.M
	return
}
func Fn1310(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	*(*int32)(unsafe.Add(a, _consts[88])) = b
	Fn25600(m, 82550096, 7)
	a = m.M
	return
}
func Fn1313(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	*(*int32)(unsafe.Add(a, _consts[95])) = b
	Fn25600(m, 82550416, 7)
	a = m.M
	return
}
func Fn1316(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, _consts[97])) = b
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	Fn25600(m, 82550736, 6)
	a = m.M
	return
}
func Fn1325(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 475289670909952
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1352(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 492465245126656
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1355(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 492469540093952
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1405(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 492456655192064
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1428(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 655270275448832
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1463(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493380073160704
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1470(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 492452360224768
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1480(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 492448065257472
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1483(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493311353683968
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1503(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 653633892909056
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1512(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493307058716672
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1526(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 633567805702144
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1535(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493371483226112
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1549(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493375778193408
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1552(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493384368128000
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1555(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 633683769819136
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1565(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = int64(1) << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (d+-1)&l0 != 0 {
				a = 0
			} else {
				if d&l0 == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn1576(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, d, w, e, f, l, n, g, o, x, h int32
	var i, p, q, j, k, r, y int32
	_, _, _ = s, w, x
	s = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2078764171264
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 < c {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	d = c<<2 + v
	if d != 0 {
		goto c
	}
b:
	if c != 0 {
		k = c
		goto a
	}
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	f = e & 2147483647
	if f != 0 {
		goto d
	}
	l = e | 2
e:
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	n = 1
	if uint32(n) < uint32(f) {
		goto f
	}
	g = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = y
	m.G0 = b + 16
	return r
a:
	r = k
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		k = o
		goto a
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	i = h & 2147483647
	if i != 0 {
		goto i
	}
	p = h | 2
j:
	*(*int32)(unsafe.Add(a, _consts[102])) = p
	q = 1
	if uint32(q) < uint32(i) {
		goto k
	}
	j = q
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	k = j
	goto a
d:
	l = e + 1
	goto e
f:
	g = f
	goto g
i:
	p = h + 1
	goto j
k:
	j = i
	goto l
}
func Fn1579(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 493388663095296
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	m.G0 = b + 16
	return
}
func Fn1584(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, g, h int32
	_ = d
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12618613915648
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn1571(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn1613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 33131377721344
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1617(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2761663971328
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 118188910051328
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1634(m, l0, l1, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3 + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn1658(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 10904921964544
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1659(m, l0, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 528280977408
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1730(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn1746(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	*(*uint16)(unsafe.Add(a, _consts[106])) = uint16(b)
	*(*uint16)(unsafe.Add(a, _consts[107])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	Fn25600(m, 82577024, 2)
	a = m.M
	return
}
func Fn1817(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 255327215812608
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1816(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return 1
}
func Fn1827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 411668320354304
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1828(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1865(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2748779069440
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1868(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7168300417024
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1867(m, l0, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn1873(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 33135672688640
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1) < 7076) & base.B2i32(uint32(a+-841) < 4294966458) & (base.B2i32(uint32(a+-964) < 4294967179) & base.B2i32(uint32(a+-3637) < 4294964629)) & base.B2i32(uint32(a+-3983) < 4294966952) & (base.B2i32(uint32(a+-6483) < 4294964798) & base.B2i32(uint32(a+-7075) < 4294966706))
}
func Fn1903(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56680683405312
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	g = Fn1904(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn1917(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56715043143680
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1738(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f & 65535
}
func Fn1919(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56740812947456
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1920(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f & 65535
}
func Fn1924(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56861072031744
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(f == 9)
}
func Fn1927(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56938381443072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(f == 2)
}
func Fn1928(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56942676410368
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(f == 1)
}
func Fn1929(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56946971377664
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(f == 3)
}
func Fn1930(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56951266344960
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(uint32(f+-1) < 5)
}
func Fn1935(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 56977036148736
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(uint32(f+-12) < 3)
}
func Fn1959(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2744484102144
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1977(m *base.Module, l0 int32) int32 {
	d := m.M
	var a float64
	var b, c int32
	a = *(*float64)(unsafe.Add(d, uint32(l0)+8))
	if base.F64_lt(base.F64_abs(a), float64(2.147483648e+09)) == 0 {
		if base.F64_gt(a, float64(0)) != 0 {
			b = 2147483647
		} else {
			b = -2147483648
		}
		if base.F64_ne(a, a) != 0 {
			c = 0
		} else {
			c = b
		}
		return c
	}
	return base.I32_trunc_sat_f64_s(a)
}
func Fn1978(m *base.Module, l0 int32) int64 {
	d := m.M
	var a float64
	var b, c int64
	a = *(*float64)(unsafe.Add(d, uint32(l0)+8))
	if base.F64_lt(base.F64_abs(a), float64(9.223372036854776e+18)) == 0 {
		if base.F64_gt(a, float64(0)) != 0 {
			b = 9223372036854775807
		} else {
			b = int64(-9223372036854775807 - 1)
		}
		if base.F64_ne(a, a) != 0 {
			c = 0
		} else {
			c = b
		}
		return c
	}
	return base.I64_trunc_sat_f64_s(a)
}
func Fn1985(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16024522981376
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn1986(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 92225832747008
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	f = Fn1981(m, i)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn1992(m *base.Module, l0 float64, l1 float64) int32 {
	var a, b int32
	var c, d, e float64
	a = base.F64_gt(l0, l1) - base.F64_gt(l1, l0)
	if a != 0 {
		b = a
	} else {
		c = float64(1)
		d = base.F64_div(c, l0)
		e = base.F64_div(c, l1)
		b = base.F64_eq(l1, l1) - base.F64_eq(l0, l0) + base.F64_gt(d, e) - base.F64_gt(e, d)
	}
	return b
}
func Fn2004(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, d, w, e, f, l, n, g, o, x, h int32
	var i, p, q, j, k, r, y int32
	_, _, _ = s, w, x
	s = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 6824703033344
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if -1 < c {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[103]))
	d = c<<2 + v
	if d != 0 {
		goto c
	}
b:
	if c != 0 {
		k = c
		goto a
	}
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	f = e & 2147483647
	if f != 0 {
		goto d
	}
	l = e | 2
e:
	*(*int32)(unsafe.Add(a, _consts[102])) = l
	n = 1
	if uint32(n) < uint32(f) {
		goto f
	}
	g = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = y
	m.G0 = b + 16
	return r
a:
	r = k
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		k = o
		goto a
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	i = h & 2147483647
	if i != 0 {
		goto i
	}
	p = h | 2
j:
	*(*int32)(unsafe.Add(a, _consts[102])) = p
	q = 1
	if uint32(q) < uint32(i) {
		goto k
	}
	j = q
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	k = j
	goto a
d:
	l = e + 1
	goto e
f:
	g = f
	goto g
i:
	p = h + 1
	goto j
k:
	j = i
	goto l
}
func Fn2013(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2478196129792
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2482491097088
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2018(m *base.Module, l0 int32) int32 {
	d := m.M
	var a float32
	var b, c int32
	a = *(*float32)(unsafe.Add(d, uint32(l0)+8))
	if base.F32_lt(base.F32_abs(a), float32(2.1474836e+09)) == 0 {
		if base.F32_gt(a, float32(0)) != 0 {
			b = 2147483647
		} else {
			b = -2147483648
		}
		if base.F32_ne(a, a) != 0 {
			c = 0
		} else {
			c = b
		}
		return c
	}
	return base.I32_trunc_sat_f32_s(a)
}
func Fn2019(m *base.Module, l0 int32) int64 {
	d := m.M
	var a float32
	var b, c int64
	a = *(*float32)(unsafe.Add(d, uint32(l0)+8))
	if base.F32_lt(base.F32_abs(a), float32(9.223372e+18)) == 0 {
		if base.F32_gt(a, float32(0)) != 0 {
			b = 9223372036854775807
		} else {
			b = int64(-9223372036854775807 - 1)
		}
		if base.F32_ne(a, a) != 0 {
			c = 0
		} else {
			c = b
		}
		return c
	}
	return base.I64_trunc_sat_f32_s(a)
}
func Fn2030(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2469606195200
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2034(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11570641895424
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11574936862720
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2040(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34076270526464
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34080565493760
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn2042(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34084860461056
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2049(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7164005449728
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22943(m, l0, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2052(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7443178323968
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2050(m, l0, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2055(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7456063225856
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2053(m, l0, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2065(m *base.Module, l0 int32) int32 {
	var k, a, b, c, d, e, f, g, h, i, j, l, n int32
	if l0 != 0 {
		k = 16
		a = int32(uint32(l0) >> (uint(k) % 32))
		if a != 0 {
			b = k
		} else {
			b = 0
		}
		if a != 0 {
			c = a
		} else {
			c = l0
		}
		d = int32(uint32(c) >> 8)
		if d != 0 {
			e = b | 8
		} else {
			e = b
		}
		if d != 0 {
			f = d
		} else {
			f = c
		}
		g = int32(uint32(f) >> 4)
		if g != 0 {
			h = e | 4
		} else {
			h = e
		}
		if g != 0 {
			i = g
		} else {
			i = f
		}
		j = int32(uint32(i) >> 2)
		if j != 0 {
			l = h | 2
		} else {
			l = h
		}
		if j != 0 {
			n = j
		} else {
			n = i
		}
		return 31 - (l | base.B2i32(1 < uint32(n)))
	}
	return 32
}
func Fn2067(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h int32
	a = 1431655765
	b = int32(uint32(l0)>>1)&a + l0&a
	c = 858993459
	d = int32(uint32(b)>>2)&c + b&c
	e = 117901063
	f = int32(uint32(d)>>4)&e + d&e
	g = 983055
	h = int32(uint32(f)>>8)&g + f&g
	return int32(uint32(h)>>16) + h&31
}
func Fn2086(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i int64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 89580132892672
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = Fn2085(m, i)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2109(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h int64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 6077378723840
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn2110(m, l0, base.I64_extend_i32_s(l1))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn2113(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b float64
	if base.F64_ne(l0, l0) != 0 {
		b = l0
		goto b
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	return l1
b:
	return b
a:
	if base.F64_le(l0, l1) != 0 {
		goto c
	}
	a = l1
d:
	b = a
	goto b
c:
	a = l0
	goto d
}
func Fn2114(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b float64
	if base.F64_ne(l0, l0) != 0 {
		b = l0
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), l0), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	return l1
b:
	return b
a:
	if base.F64_ge(l0, l1) != 0 {
		goto c
	}
	a = l1
d:
	b = a
	goto b
c:
	a = l0
	goto d
}
func Fn2115(m *base.Module, l0 float32, l1 float32) float32 {
	var a, b float32
	if base.F32_ne(l0, l0) != 0 {
		b = l0
		goto b
	}
	if base.F32_ne(l0, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(l1, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(base.F32_div(float32(1), l1), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto a
	}
	return l1
b:
	return b
a:
	if base.F32_le(l0, l1) != 0 {
		goto c
	}
	a = l1
d:
	b = a
	goto b
c:
	a = l0
	goto d
}
func Fn2116(m *base.Module, l0 float32, l1 float32) float32 {
	var a, b float32
	if base.F32_ne(l0, l0) != 0 {
		b = l0
		goto b
	}
	if base.F32_ne(base.F32_div(float32(1), l0), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto a
	}
	if base.F32_ne(l0, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(l1, float32(0)) != 0 {
		goto a
	}
	return l1
b:
	return b
a:
	if base.F32_ge(l0, l1) != 0 {
		goto c
	}
	a = l1
d:
	b = a
	goto b
c:
	a = l0
	goto d
}
func Fn2119(m *base.Module, l0 float64) float64 {
	var a float64
	if base.F64_eq(l0, l0) != 0 {
		if base.F64_lt(l0, float64(0)) != 0 {
			a = float64(-1)
		} else {
			if base.F64_gt(l0, float64(0)) == 0 {
				a = l0
			} else {
				a = float64(1)
			}
		}
		return a
	}
	return l0
}
func Fn2126(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2465311227904
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2473901162496
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 38654705664
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn2161(m, l0, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 618475290624
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2170(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 691489734656
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1706(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1614907703296
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1740(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1760936591360
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2187(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18322330484736
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1852(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18326625452032
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1853(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18330920419328
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1854(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18335215386624
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1852(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18356690223104
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1846(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2211(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18360985190400
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1573(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18365280157696
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1845(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18369575124992
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1844(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18373870092288
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1585(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12378095747072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1571(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12408160518144
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1626(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12502649798656
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1752(m, l0, l1, l2, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12506944765952
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1852(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12558484373504
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1854(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12562779340800
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1852(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12592844111872
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1846(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2239(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12597139079168
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1573(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12601434046464
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1845(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12605729013760
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1844(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12610023981056
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1585(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 12614318948352
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1849(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return l0
}
func Fn2250(m *base.Module) int64 {
	a := m.M
	var e, f, d, b, g, h, c, i, j, k, l int32
	var n int64
	_, _ = e, i
	e = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3264175144960
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - d
	m.G0 = c
	i = Fn25631(m, 82484268, c)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + d
	k = base.I32_div_s(j, int32(1000000))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = l
	m.G0 = b + 16
	return n*1000 + base.I64_extend_i32_s(k)
}
func Fn2259(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	Fn25600(m, 82591608, 3)
	a = m.M
	return
}
func Fn2275(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45569603010560
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45573897977856
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn2375(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 145552146694144
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2373(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2394(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	Fn25600(m, 82594848, 7)
	a = m.M
	return
}
func Fn2407(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = b
	*(*int32)(unsafe.Add(a, _consts[122])) = b
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	*(*int32)(unsafe.Add(a, _consts[124])) = b
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	*(*int32)(unsafe.Add(a, _consts[126])) = b
	Fn25600(m, 82596176, 6)
	a = m.M
	return
}
func Fn2409(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	*(*int32)(unsafe.Add(a, _consts[128])) = b
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	*(*int32)(unsafe.Add(a, _consts[130])) = b
	Fn25600(m, 82596208, 4)
	a = m.M
	return
}
func Fn2564(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = b
	*(*int32)(unsafe.Add(a, _consts[132])) = b
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	*(*int32)(unsafe.Add(a, _consts[136])) = b
	Fn25600(m, 82606592, 6)
	a = m.M
	return
}
func Fn2678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn2717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn2866(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = b
	*(*int32)(unsafe.Add(a, _consts[138])) = b
	*(*int32)(unsafe.Add(a, _consts[139])) = b
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	Fn25600(m, 82622704, 4)
	a = m.M
	return
}
func Fn2882(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	if 10 < uint32(a) {
		goto a
	}
	if int32(1)<<(uint(a)%32)&1320 != 0 {
		c = 30
		goto b
	}
	if a != 1 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	b = 28
d:
	return b
b:
	return c
a:
	c = 31
	goto b
c:
	b = 29
	goto d
}
func Fn2890(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 234977660764160
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	g = Fn2876(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 235939733438464
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2905(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn2973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 236708532584448
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2970(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return int32(uint32(f) >> 31)
}
func Fn2981(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b int64
	c = int64(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
	d = int64(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	e = int64(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	f = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	b = c*60000000000 + d*3600000000000 + e*1000000000 + f
	return base.I32_wrap_i64(int64(uint64(b)>>32) ^ b)
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 236820201734144
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn2960(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn3002(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	*(*int32)(unsafe.Add(a, _consts[143])) = b
	*(*int32)(unsafe.Add(a, _consts[144])) = b
	*(*int32)(unsafe.Add(a, _consts[145])) = b
	*(*int32)(unsafe.Add(a, _consts[146])) = b
	Fn25600(m, 82625568, 6)
	a = m.M
	return
}
func Fn3040(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 216225833549824
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3449(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn3047(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	*(*int32)(unsafe.Add(a, _consts[148])) = b
	*(*int32)(unsafe.Add(a, _consts[149])) = b
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	Fn25600(m, 82627792, 5)
	a = m.M
	return
}
func Fn3172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-432) < 3545) & base.B2i32(uint32(a+-3855) < 4294963875) & (base.B2i32(uint32(a+-3879) < 4294967288) & base.B2i32(uint32(a+-3887) < 4294967292)) & base.B2i32(uint32(a+-3967) < 4294967218) & base.B2i32(uint32(a&-5+-3971) < 4294967294)
}
func Fn3213(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	Fn25600(m, 82637664, 5)
	a = m.M
	return
}
func Fn3255(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	*(*int32)(unsafe.Add(a, _consts[159])) = b
	*(*int32)(unsafe.Add(a, _consts[160])) = b
	Fn25600(m, 82638784, 4)
	a = m.M
	return
}
func Fn3258(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	*(*int32)(unsafe.Add(a, _consts[162])) = b
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	*(*int32)(unsafe.Add(a, _consts[164])) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	Fn25600(m, 82639088, 6)
	a = m.M
	return
}
func Fn3271(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	*(*int32)(unsafe.Add(a, _consts[171])) = b
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	Fn25600(m, 82639424, 7)
	a = m.M
	return
}
func Fn3289(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = b
	*(*int32)(unsafe.Add(a, _consts[175])) = b
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	Fn25600(m, 82640400, 6)
	a = m.M
	return
}
func Fn3298(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	*(*int32)(unsafe.Add(a, _consts[185])) = b
	Fn25600(m, 82641488, 6)
	a = m.M
	return
}
func Fn3300(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i int32
	var c int64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 240797341450240
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = 1
	g = Fn3374(m, c, c, 90, 92)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn3307(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 240964845174784
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3372(m, 1, 4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn3314(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i int32
	var c int64
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 241020679749632
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = 1
	g = Fn3374(m, c, c, 52, 53)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3789) < 3378) & base.B2i32(uint32(a+-3799) < 4294967288) & (base.B2i32(uint32(a+-3851) < 4294967248) & base.B2i32(uint32(a+-3959) < 4294967192)) & (base.B2i32(uint32(a+-4973) < 4294966288) & base.B2i32(uint32(a+-7165) < 4294965106))
}
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -48
	return base.B2i32(uint32(a+-3799) < 4294967291) & (base.B2i32(a != 3791) & (base.B2i32(uint32(a+-450) < 6717) & base.B2i32(uint32(a+-460) < 4294967288) & base.B2i32(uint32(a+-3789) < 4294963969))) & (base.B2i32(uint32(a+-3851) < uint32(b)) & base.B2i32(uint32(a+-3959) < 4294967192)) & (base.B2i32(uint32(a+-4013) < uint32(b)) & base.B2i32(uint32(a+-4973) < 4294966338)) & base.B2i32(uint32(a+-7165) < 4294965106)
}
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3851) < 4294967239) & (base.B2i32(a != 3791) & (base.B2i32(uint32(a+-450) < 7543) & base.B2i32(uint32(a+-460) < 4294967288) & base.B2i32(uint32(a+-3789) < 4294963969))) & (base.B2i32(uint32(a+-3959) < 4294967192) & base.B2i32(uint32(a+-4973) < 4294966288)) & (base.B2i32(uint32(a+-7165) < 4294965106) & base.B2i32(uint32(a+-7991) < 4294966472))
}
func Fn3346(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	*(*int32)(unsafe.Add(a, _consts[188])) = b
	*(*int32)(unsafe.Add(a, _consts[189])) = b
	*(*int32)(unsafe.Add(a, _consts[190])) = b
	*(*int32)(unsafe.Add(a, _consts[191])) = b
	*(*int32)(unsafe.Add(a, _consts[192])) = b
	Fn25600(m, 82642864, 7)
	a = m.M
	return
}
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3837) < 698) & base.B2i32(uint32(a+-3883) < 4294967252) & (base.B2i32(uint32(a+-3987) < 4294967194) & base.B2i32(uint32(a+-3999) < 4294967288)) & (base.B2i32(uint32(a+-4027) < 4294967282) & base.B2i32(uint32(a+-4533) < 4294966792))
}
func Fn3373(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 237142324281344
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3374(m, l0, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn3407(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[193])) = b
	*(*int32)(unsafe.Add(a, _consts[194])) = b
	*(*int32)(unsafe.Add(a, _consts[195])) = b
	*(*int32)(unsafe.Add(a, _consts[196])) = b
	*(*int32)(unsafe.Add(a, _consts[197])) = b
	Fn25600(m, 82645904, 5)
	a = m.M
	return
}
func Fn3419(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 13932873908224
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3412(m, l0, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn3447(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[198])) = b
	*(*int32)(unsafe.Add(a, _consts[199])) = b
	*(*int32)(unsafe.Add(a, _consts[200])) = b
	*(*int32)(unsafe.Add(a, _consts[201])) = b
	Fn25600(m, 82648304, 4)
	a = m.M
	return
}
func Fn3509(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 65790309040128
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3510(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 83876416323584
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3602(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return 1
}
func Fn3700(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = b
	*(*int32)(unsafe.Add(a, _consts[203])) = b
	*(*int32)(unsafe.Add(a, _consts[204])) = b
	*(*int32)(unsafe.Add(a, _consts[205])) = b
	Fn25600(m, 82655308, 2)
	a = m.M
	return
}
func Fn3718(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[206])) = b
	*(*int32)(unsafe.Add(a, _consts[207])) = b
	*(*int32)(unsafe.Add(a, _consts[208])) = b
	*(*int32)(unsafe.Add(a, _consts[209])) = b
	*(*int32)(unsafe.Add(a, _consts[210])) = b
	*(*int32)(unsafe.Add(a, _consts[211])) = b
	Fn25600(m, 82657440, 6)
	a = m.M
	return
}
func Fn3792(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, d, h, e, i, f int32
	c = 0
	g = m.G0
	b = g - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 123488899694592
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == c {
		f = c
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		f = i
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return f
}
func Fn3793(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, d, h, e, i, f int32
	c = 0
	g = m.G0
	b = g - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 123493194661888
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == c {
		f = c
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		f = i
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return f
}
func Fn3796(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, b, g, h, c, i, j, k int32
	var l int64
	_ = e
	e = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429243326529536
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	l = Fn25633(m)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	m.G0 = c + d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = k
	m.G0 = b + 16
	return
}
func Fn3807(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 758783282249728
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1610(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn3810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 213554363891712
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3811(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn3909(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[212])) = b
	*(*int32)(unsafe.Add(a, _consts[213])) = b
	*(*int32)(unsafe.Add(a, _consts[214])) = b
	*(*int32)(unsafe.Add(a, _consts[215])) = b
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	Fn25600(m, 82664832, 5)
	a = m.M
	return
}
func Fn3911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11587821764608
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3392(m, l0, l1, float32(0.75))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn3917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11643656339456
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3385(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return base.B2i32(f != h)
}
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 11699490914304
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3462(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45492293599232
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return
}
func Fn3946(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 243524645683200
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3942(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.G0 = b + 16
	return h
}
func Fn4003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 55671366090752
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4004(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return base.B2i32(f != h)
}
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15788299780096
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4065(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4072(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15887084027904
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4073(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4075(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15899968929792
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4076(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4077(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -4
	return base.B2i32(uint32(a+-862) < 78) & base.B2i32(a&1016 != 888) & (base.B2i32(uint32(a+-903) < 4294967291) & base.B2i32(uint32(a+-907) < 4294967294)) & (base.B2i32(uint32(a+-913) < uint32(b)) & base.B2i32(uint32(a+-919) < uint32(b))) & (base.B2i32(uint32(a+-924) < 4294967293) & base.B2i32(uint32(a+-936) < 4294967286))
}
func Fn4080(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15955803504640
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3916(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1497) < 6794) & base.B2i32(uint32(a+-1509) < 4294967294) & (base.B2i32(uint32(a+-3969) < 4294964840) & base.B2i32(uint32(a+-4347) < 4294966920)) & base.B2i32(uint32(a+-6365) < 4294965282) & (base.B2i32(uint32(a+-7025) < 4294966638) & base.B2i32(uint32(a+-8289) < 4294966034))
}
func Fn4097(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 172816599089152
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4093(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.G0 = b + 16
	return h
}
func Fn4125(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, d, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		e = 0
		f = *(*int32)(unsafe.Add(a, _consts[104]))
		g = *(*int32)(unsafe.Add(a, _consts[103]))
		h = base.I32_div_s(l0-g, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		if c != 0 {
			d = c
		} else {
			d = l0
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + -1
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 1
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		return k
	}
	return 0
}
func Fn4129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 14933601288192
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn3706(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4205(m *base.Module, l0 int32) float64 {
	c := m.M
	var a, b int64
	a = *(*int64)(unsafe.Add(c, uint32(l0)+8))
	b = (a*8602081037417187945 + 277363943098) & 281474976710655
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = b
	return base.F64_mul(base.F64_convert_i64_u(int64(uint64(b)>>21)|(a*806876925344+352)&9007199120523264), float64(1.1102230246251565e-16))
}
func Fn4234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 437360814718976
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4235(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 349734891945984
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4240(m, l0, l1, l2, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, g, h, i, j, k, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	c = 2048
	g = base.I32_div_s(l0-f, c)
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[217]))
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	k = base.I32_div_s(l0-j, c)
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(b)
	if l1 != 0 {
		d = l1
	} else {
		d = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	return
}
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 144843477090304
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4288(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return base.B2i32(f != h)
}
func Fn4392(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, g, h int32
	_ = d
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34471407517696
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn4393(m, l0, c, float32(0.75))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34501472288768
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4393(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2895) < 4934) & base.B2i32(uint32(a+-4063) < 4294966130) & (base.B2i32(uint32(a+-5749) < 4294965612) & base.B2i32(uint32(a+-6657) < 4294966390)) & (base.B2i32(uint32(a+-7505) < 4294966452) & base.B2i32(uint32(a+-7637) < 4294967166)) & (base.B2i32(uint32(a+-7781) < 4294967154) & base.B2i32(uint32(a+-7827) < 4294967254))
}
func Fn4457(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 820712415690752
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82689024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251702263414784
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1923(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return base.B2i32(f != h)
}
func Fn4525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251706558382080
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1924(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4531(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 251715148316672
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = f
	m.G0 = a + 16
	return base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1+-127) < 33)
}
func Fn4537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251710853349376
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1933(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251719443283968
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1932(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251732328185856
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1930(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251736623153152
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1931(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251689378512896
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1927(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251740918120448
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1935(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251745213087744
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1929(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251693673480192
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1928(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251697968447488
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn1936(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4674(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17459042058240
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4673(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4683(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 156847910682624
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4911(m, l0, -1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 156993939570688
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4955(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4814(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 18266495909888
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4668(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn4848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 40338332844032
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4849(m, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 167323335917568
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4849(m, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 63995012710400
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4849(m, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn4982(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 148004573020160
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4973(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.G0 = b + 16
	return h
}
func Fn4984(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == h {
		b = c
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i != 0 {
		b = c
		goto b
	}
	b = int32(uint32(d^-1) >> 31)
b:
	*(*int32)(unsafe.Add(a, _consts[28])) = e
	return b
}
func Fn5021(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15406047690752
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn5012(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5022(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15530601742336
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Fn5023(m, l0, f, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn5063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7919919693824
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn5062(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5098(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 10844792422400
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn5064(m, l0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5106(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16192026705920
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4657(m, base.B2i32(l0 != c))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 40102109642752
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn4849(m, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 251766687924224
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn4466(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn5319(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[218])) = b
	*(*int32)(unsafe.Add(a, _consts[219])) = b
	*(*int32)(unsafe.Add(a, _consts[220])) = b
	*(*int32)(unsafe.Add(a, _consts[221])) = b
	Fn25600(m, 82734848, 4)
	a = m.M
	return
}
func Fn5452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 727563164975104
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5453(m, l0, l1, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 821257876537344
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5463(m, l0, l1, l2, 512)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn5548(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 450340205887488
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5541(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.G0 = b + 16
	return h
}
func Fn5763(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[222])) = b
	*(*int32)(unsafe.Add(a, _consts[223])) = b
	*(*int32)(unsafe.Add(a, _consts[224])) = b
	*(*int32)(unsafe.Add(a, _consts[225])) = b
	*(*int32)(unsafe.Add(a, _consts[226])) = b
	*(*int32)(unsafe.Add(a, _consts[227])) = b
	Fn25600(m, 82759664, 6)
	a = m.M
	return
}
func Fn5777(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 72846940307456
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17726(m, float64(10))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn5807(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 450228536737792
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5808(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.G0 = b + 16
	return h
}
func Fn5810(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 450237126672384
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5808(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.G0 = b + 16
	return h
}
func Fn5820(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 450666623401984
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn5808(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.G0 = b + 16
	return h
}
func Fn5838(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 571338024550400
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 82761936)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5874(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[228])) = b
	*(*int32)(unsafe.Add(a, _consts[229])) = b
	*(*int32)(unsafe.Add(a, _consts[230])) = b
	*(*int32)(unsafe.Add(a, _consts[231])) = b
	*(*int32)(unsafe.Add(a, _consts[232])) = b
	*(*int32)(unsafe.Add(a, _consts[233])) = b
	Fn25600(m, 82763536, 6)
	a = m.M
	return
}
func Fn5880(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, i, j, b int32
	_, _ = d, h
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	c = 1
	f = *(*int32)(unsafe.Add(a, _consts[234]))
	if l0 == f {
		b = c
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[235]))
		if l0 == g {
			b = c
		} else {
			h = 0
			i = *(*int32)(unsafe.Add(a, _consts[236]))
			j = *(*int32)(unsafe.Add(a, _consts[237]))
			b = base.B2i32(l0 == i) | base.B2i32(l0 == j)
		}
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = e
	return b
}
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1844) < 5249) & base.B2i32(uint32(a+-1950) < 4294967194) & (base.B2i32(uint32(a+-4977) < 4294964351) & base.B2i32(uint32(a+-4984) < 4294967291)) & (base.B2i32(uint32(a+-6817) < 4294965465) & base.B2i32(uint32(a+-6821) < 4294967294)) & (base.B2i32(uint32(a+-6903) < 4294967216) & base.B2i32(uint32(a+-7069) < 4294967132)) & base.B2i32(uint32(a+-7087) < 4294967280)
}
func Fn5936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 452045307904000
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn5937(m, l0, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn5947(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[238])) = b
	*(*int32)(unsafe.Add(a, _consts[239])) = b
	*(*int32)(unsafe.Add(a, _consts[240])) = b
	*(*int32)(unsafe.Add(a, _consts[241])) = b
	Fn25600(m, 82766336, 4)
	a = m.M
	return
}
func Fn5953(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[242])) = b
	*(*int32)(unsafe.Add(a, _consts[243])) = b
	*(*int32)(unsafe.Add(a, _consts[244])) = b
	*(*int32)(unsafe.Add(a, _consts[245])) = b
	Fn25600(m, 82766912, 4)
	a = m.M
	return
}
func Fn6042(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if b != 0 {
	} else {
		c = 0
		d = *(*int32)(unsafe.Add(a, _consts[246]))
		e = *(*int32)(unsafe.Add(a, _consts[104]))
		f = *(*int32)(unsafe.Add(a, _consts[103]))
		g = base.I32_div_s(l0-f, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	}
	return
}
func Fn6225(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[247])) = b
	*(*int32)(unsafe.Add(a, _consts[248])) = b
	*(*int32)(unsafe.Add(a, _consts[249])) = b
	*(*int32)(unsafe.Add(a, _consts[250])) = b
	Fn25600(m, 82786512, 4)
	a = m.M
	return
}
func Fn6226(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = 0
	c = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	if uint32(c+-5062) < 4294967261 {
		a = b
		goto a
	}
	d = c + -5031
	if 24 < uint32(d) {
		goto b
	}
	if int32(1)<<(uint(d)%32)&16908289 != 0 {
		a = b
		goto a
	}
b:
	a = 1
a:
	return a
}
func Fn6605(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 542261095956480
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6340(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6606(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 542265390923776
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6340(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 542364175171584
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6611(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6682(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	a = *(*int32)(unsafe.Add(d, uint32(l1)+16))
	c = a & 8188
	b = a & 8190
	return base.B2i32(c != 7920) & (base.B2i32(b != 7914) & (base.B2i32(b != 7910) & (base.B2i32(4294967181 < uint32(a+-7950)) & base.B2i32(27 < uint32(a+-7856)) & base.B2i32(b != 7838) & base.B2i32(7 < uint32(a+-7886)) & base.B2i32(9 < uint32(a+-7898))))) & (base.B2i32(uint32(a+-7942) < 4294967288) & base.B2i32(c != 7944))
}
func Fn6699(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 833245130260480
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6340(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 833442698756096
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6696(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6714(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 825840606642176
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3704(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 817813312765952
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6712(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 834331756986368
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6835(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 880360921497600
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6840(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 878295042228224
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return
}
func Fn6850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 878423891247104
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn6848(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn6892(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[251])) = b
	*(*int32)(unsafe.Add(a, _consts[252])) = b
	*(*int32)(unsafe.Add(a, _consts[253])) = b
	*(*int32)(unsafe.Add(a, _consts[254])) = b
	Fn25600(m, 82803520, 4)
	a = m.M
	return
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 830874308313088
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn6896(m, l0, l1, l2, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn7064(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 866221889159168
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn7063(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn7135(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 867398710198272
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn7134(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn7178(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 868974963195904
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn7177(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn7427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn7693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 881640821751808
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn7691(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn7700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 881567807307776
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn7679(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn7701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 881572102275072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn7699(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = l3
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	g = base.I32_div_s(l0-f, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l2 != 0 {
		b = l2
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[255]))
		b = h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	return
}
func Fn7808(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 821932186402816
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7809(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 3
	} else {
		c = 1
	}
	return c
}
func Fn7821(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 533439233130496
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7813(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 9484
	} else {
		c = 44
	}
	return c
}
func Fn7823(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 533443528097792
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7813(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 9488
	} else {
		c = 46
	}
	return c
}
func Fn7825(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 533452118032384
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7813(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 9496
	} else {
		c = 39
	}
	return c
}
func Fn7833(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 587985317789696
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn7832(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	i = base.I32_div_s(f, int32(2))
	return i
}
func Fn7886(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 533409168359424
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn7813(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	if g != 0 {
		c = 9552
	} else {
		c = 61
	}
	return c
}
func Fn7933(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[256])) = b
	*(*int32)(unsafe.Add(a, _consts[257])) = b
	*(*int32)(unsafe.Add(a, _consts[258])) = b
	*(*int32)(unsafe.Add(a, _consts[259])) = b
	Fn25600(m, 82845968, 4)
	a = m.M
	return
}
func Fn8033(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[260])) = b
	*(*int32)(unsafe.Add(a, _consts[261])) = b
	*(*int32)(unsafe.Add(a, _consts[262])) = b
	*(*int32)(unsafe.Add(a, _consts[263])) = b
	Fn25600(m, 82849328, 4)
	a = m.M
	return
}
func Fn8036(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[264])) = b
	*(*int32)(unsafe.Add(a, _consts[265])) = b
	*(*int32)(unsafe.Add(a, _consts[266])) = b
	*(*int32)(unsafe.Add(a, _consts[267])) = b
	*(*int32)(unsafe.Add(a, _consts[268])) = b
	Fn25600(m, 82849632, 5)
	a = m.M
	return
}
func Fn8040(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[269])) = b
	*(*int32)(unsafe.Add(a, _consts[270])) = b
	*(*int32)(unsafe.Add(a, _consts[271])) = b
	*(*int32)(unsafe.Add(a, _consts[272])) = b
	*(*int32)(unsafe.Add(a, _consts[273])) = b
	*(*int32)(unsafe.Add(a, _consts[274])) = b
	Fn25600(m, 82849952, 6)
	a = m.M
	return
}
func Fn8109(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[275])) = b
	*(*int32)(unsafe.Add(a, _consts[276])) = b
	*(*int32)(unsafe.Add(a, _consts[277])) = b
	*(*int32)(unsafe.Add(a, _consts[278])) = b
	Fn25600(m, 82856288, 4)
	a = m.M
	return
}
func Fn8112(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[279])) = b
	*(*int32)(unsafe.Add(a, _consts[280])) = b
	*(*int32)(unsafe.Add(a, _consts[281])) = b
	*(*int32)(unsafe.Add(a, _consts[282])) = b
	*(*int32)(unsafe.Add(a, _consts[283])) = b
	*(*int32)(unsafe.Add(a, _consts[284])) = b
	*(*int32)(unsafe.Add(a, _consts[285])) = b
	Fn25600(m, 82856592, 7)
	a = m.M
	return
}
func Fn8281(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[286])) = b
	*(*int32)(unsafe.Add(a, _consts[287])) = b
	*(*int32)(unsafe.Add(a, _consts[288])) = b
	*(*int32)(unsafe.Add(a, _consts[289])) = b
	Fn25600(m, 82860944, 4)
	a = m.M
	return
}
func Fn8386(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[290])) = b
	*(*int32)(unsafe.Add(a, _consts[291])) = b
	*(*int32)(unsafe.Add(a, _consts[292])) = b
	*(*int32)(unsafe.Add(a, _consts[293])) = b
	*(*uint8)(unsafe.Add(a, _consts[294])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[295])) = b
	Fn25600(m, 82867104, 5)
	a = m.M
	return
}
func Fn8464(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[296])) = b
	*(*int32)(unsafe.Add(a, _consts[297])) = b
	*(*int32)(unsafe.Add(a, _consts[298])) = b
	*(*int32)(unsafe.Add(a, _consts[299])) = b
	*(*int32)(unsafe.Add(a, _consts[300])) = b
	*(*int32)(unsafe.Add(a, _consts[301])) = b
	*(*int32)(unsafe.Add(a, _consts[302])) = b
	Fn25600(m, 82868496, 7)
	a = m.M
	return
}
func Fn8618(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-3137) < 1192) & base.B2i32(uint32(a+-3759) < 4294967172) & (base.B2i32(uint32(a+-4071) < 4294966986) & base.B2i32(uint32(a+-4109) < 4294967260)) & (base.B2i32(uint32(a+-4179) < 4294967288) & base.B2i32(uint32(a+-4201) < 4294967286)) & (base.B2i32(uint32(a+-4227) < uint32(b)) & base.B2i32(uint32(a+-4321) < 4294967214)) & base.B2i32(uint32(a+-4327) < uint32(b))
}
func Fn8626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 362130167562240
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn8637(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[303])) = b
	*(*int32)(unsafe.Add(a, _consts[304])) = b
	*(*int32)(unsafe.Add(a, _consts[305])) = b
	*(*int32)(unsafe.Add(a, _consts[306])) = b
	Fn25600(m, 82878144, 4)
	a = m.M
	return
}
func Fn8654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 77743203024896
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8655(m, l0, l1, l2, l3, l4, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn8693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 269917219717120
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363431542652928
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn8806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 361601886584832
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 363788024938496
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn9039(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[307])) = b
	*(*int32)(unsafe.Add(a, _consts[308])) = b
	*(*int32)(unsafe.Add(a, _consts[309])) = b
	*(*int32)(unsafe.Add(a, _consts[310])) = b
	Fn25600(m, 82895728, 4)
	a = m.M
	return
}
func Fn9042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 193118909497344
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9043(m, l0, 1, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn9068(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[311])) = b
	*(*int32)(unsafe.Add(a, _consts[312])) = b
	*(*int32)(unsafe.Add(a, _consts[313])) = b
	*(*int32)(unsafe.Add(a, _consts[314])) = b
	*(*int32)(unsafe.Add(a, _consts[315])) = b
	*(*int32)(unsafe.Add(a, _consts[316])) = b
	Fn25600(m, 82896800, 6)
	a = m.M
	return
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 291881682468864
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn9115(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[317])) = b
	*(*int32)(unsafe.Add(a, _consts[318])) = b
	*(*int32)(unsafe.Add(a, _consts[319])) = b
	*(*int32)(unsafe.Add(a, _consts[320])) = b
	*(*int32)(unsafe.Add(a, _consts[321])) = b
	*(*uint8)(unsafe.Add(a, _consts[322])) = uint8(b)
	Fn25600(m, 82899152, 5)
	a = m.M
	return
}
func Fn9329(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45075681771520
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17726(m, float64(0))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn9393(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[323])) = b
	*(*int32)(unsafe.Add(a, _consts[324])) = b
	*(*int32)(unsafe.Add(a, _consts[325])) = b
	*(*int32)(unsafe.Add(a, _consts[326])) = b
	Fn25600(m, 82911056, 4)
	a = m.M
	return
}
func Fn9409(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 69398081568768
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[327]))
	Fn9396(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn9624(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[328])) = b
	*(*int32)(unsafe.Add(a, _consts[329])) = b
	*(*int32)(unsafe.Add(a, _consts[330])) = b
	*(*int32)(unsafe.Add(a, _consts[331])) = b
	*(*int32)(unsafe.Add(a, _consts[332])) = b
	*(*int32)(unsafe.Add(a, _consts[333])) = b
	*(*int32)(unsafe.Add(a, _consts[334])) = b
	*(*int32)(unsafe.Add(a, _consts[335])) = b
	Fn25600(m, 82921184, 8)
	a = m.M
	return
}
func Fn9641(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[336])) = b
	*(*int32)(unsafe.Add(a, _consts[337])) = b
	*(*int32)(unsafe.Add(a, _consts[338])) = b
	*(*int32)(unsafe.Add(a, _consts[339])) = b
	*(*int32)(unsafe.Add(a, _consts[340])) = b
	*(*int32)(unsafe.Add(a, _consts[341])) = b
	Fn25600(m, 82921776, 6)
	a = m.M
	return
}
func Fn9678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 452689552998400
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9679(m, l0, l1, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn9715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	b := m.M
	var d, e, a, f, g, h int32
	var c float64
	_, _ = d, g
	d = 0
	c = float64(0)
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 580512074694656
	f = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	g = Fn9710(m, a, a, a, a, c, c, a, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32) int32 {
	b := m.M
	var d, e, a, f, g, h int32
	var c float64
	_, _ = d, g
	d = 0
	c = float64(0)
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 582474874748928
	f = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	g = Fn9710(m, a, a, a, a, c, c, a, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9985(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	b := m.M
	var e, a, c, d, f float64
	e = *(*float64)(unsafe.Add(b, uint32(l0)+32))
	a = base.F64_mul(e, float64(0.5))
	if base.F64_le(l2, a) == 0 {
		c = base.F64_div(base.F64_sub(l2, a), a)
	} else {
		c = base.F64_sub(float64(1), base.F64_div(l2, a))
	}
	d = *(*float64)(unsafe.Add(b, uint32(l0)+16))
	f = *(*float64)(unsafe.Add(b, uint32(l0)+24))
	return base.F64_add(d, base.F64_mul(c, base.F64_sub(f, d)))
}
func Fn10171(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[342])) = b
	*(*int32)(unsafe.Add(a, _consts[343])) = b
	*(*int32)(unsafe.Add(a, _consts[344])) = b
	*(*int32)(unsafe.Add(a, _consts[345])) = b
	*(*int32)(unsafe.Add(a, _consts[346])) = b
	Fn25600(m, 82948128, 5)
	a = m.M
	return
}
func Fn10248(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[347])) = b
	*(*int32)(unsafe.Add(a, _consts[348])) = b
	*(*int32)(unsafe.Add(a, _consts[349])) = b
	*(*int32)(unsafe.Add(a, _consts[350])) = b
	Fn25600(m, 82950528, 4)
	a = m.M
	return
}
func Fn10295(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[351])) = b
	*(*int32)(unsafe.Add(a, _consts[352])) = b
	*(*int32)(unsafe.Add(a, _consts[353])) = b
	*(*int32)(unsafe.Add(a, _consts[354])) = b
	*(*int32)(unsafe.Add(a, _consts[355])) = b
	Fn25600(m, 82953632, 5)
	a = m.M
	return
}
func Fn10392(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 699929345392640
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn10390(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn10393(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 699933640359936
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn10390(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn10401(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 700255762907136
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn10399(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn10402(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 700260057874432
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn10399(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn10520(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 32547262169088
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9032(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn10524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	return
}
func Fn10562(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[356])) = b
	*(*int32)(unsafe.Add(a, _consts[357])) = b
	*(*int32)(unsafe.Add(a, _consts[358])) = b
	*(*int32)(unsafe.Add(a, _consts[359])) = b
	*(*int32)(unsafe.Add(a, _consts[360])) = b
	Fn25600(m, 82965472, 5)
	a = m.M
	return
}
func Fn10567(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[361])) = b
	*(*int32)(unsafe.Add(a, _consts[362])) = b
	*(*int32)(unsafe.Add(a, _consts[363])) = b
	*(*int32)(unsafe.Add(a, _consts[364])) = b
	*(*int32)(unsafe.Add(a, _consts[365])) = b
	Fn25600(m, 82966048, 5)
	a = m.M
	return
}
func Fn10613(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[366])) = b
	*(*int32)(unsafe.Add(a, _consts[367])) = b
	*(*int32)(unsafe.Add(a, _consts[368])) = b
	*(*int32)(unsafe.Add(a, _consts[369])) = b
	*(*int32)(unsafe.Add(a, _consts[370])) = b
	*(*int32)(unsafe.Add(a, _consts[371])) = b
	*(*int32)(unsafe.Add(a, _consts[372])) = b
	*(*int32)(unsafe.Add(a, _consts[373])) = b
	Fn25600(m, 82969600, 8)
	a = m.M
	return
}
func Fn10635(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[374])) = b
	*(*int32)(unsafe.Add(a, _consts[375])) = b
	*(*int32)(unsafe.Add(a, _consts[376])) = b
	*(*int32)(unsafe.Add(a, _consts[377])) = b
	Fn25600(m, 82971408, 4)
	a = m.M
	return
}
func Fn10660(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[378])) = b
	*(*int32)(unsafe.Add(a, _consts[379])) = b
	*(*int32)(unsafe.Add(a, _consts[380])) = b
	*(*int32)(unsafe.Add(a, _consts[381])) = b
	Fn25600(m, 82972528, 4)
	a = m.M
	return
}
func Fn10708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 679017149628416
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn10707(m, l0, l1, l2, l3, l4, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn10781(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 419180218155008
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn18204(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn10862(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[382])) = b
	*(*int32)(unsafe.Add(a, _consts[383])) = b
	*(*int32)(unsafe.Add(a, _consts[384])) = b
	*(*int32)(unsafe.Add(a, _consts[385])) = b
	*(*int32)(unsafe.Add(a, _consts[386])) = b
	Fn25600(m, 82988336, 5)
	a = m.M
	return
}
func Fn10874(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[387])) = 0
	*(*int32)(unsafe.Add(a, _consts[388])) = b
	*(*int32)(unsafe.Add(a, _consts[389])) = b
	*(*int32)(unsafe.Add(a, _consts[390])) = b
	*(*int32)(unsafe.Add(a, _consts[391])) = b
	*(*int32)(unsafe.Add(a, _consts[392])) = b
	Fn25600(m, 82989792, 5)
	a = m.M
	return
}
func Fn10875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 394784803913728
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn10786(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn10879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 394797688815616
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn10787(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn10885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 394819163652096
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn10788(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn10889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 394870703259648
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn10789(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn10897(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[393])) = b
	*(*int32)(unsafe.Add(a, _consts[394])) = b
	*(*int32)(unsafe.Add(a, _consts[395])) = b
	*(*int32)(unsafe.Add(a, _consts[396])) = b
	Fn25600(m, 82990096, 4)
	a = m.M
	return
}
func Fn11006(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[397])) = b
	*(*int32)(unsafe.Add(a, _consts[398])) = b
	*(*int32)(unsafe.Add(a, _consts[399])) = b
	*(*int32)(unsafe.Add(a, _consts[400])) = b
	*(*int32)(unsafe.Add(a, _consts[401])) = b
	*(*int32)(unsafe.Add(a, _consts[402])) = b
	*(*int32)(unsafe.Add(a, _consts[403])) = b
	Fn25600(m, 82991632, 7)
	a = m.M
	return
}
func Fn11015(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[404])) = b
	*(*int32)(unsafe.Add(a, _consts[405])) = b
	*(*int32)(unsafe.Add(a, _consts[406])) = b
	*(*int32)(unsafe.Add(a, _consts[407])) = b
	*(*int32)(unsafe.Add(a, _consts[408])) = b
	*(*int32)(unsafe.Add(a, _consts[409])) = b
	Fn25600(m, 82992288, 6)
	a = m.M
	return
}
func Fn11025(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[410])) = b
	*(*int32)(unsafe.Add(a, _consts[411])) = b
	*(*int32)(unsafe.Add(a, _consts[412])) = b
	*(*int32)(unsafe.Add(a, _consts[413])) = b
	Fn25600(m, 82992592, 4)
	a = m.M
	return
}
func Fn11169(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 690587791523840
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn11119(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn11200(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 690115345121280
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn11195(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn11206(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[414])) = b
	*(*int32)(unsafe.Add(a, _consts[415])) = b
	*(*int32)(unsafe.Add(a, _consts[416])) = b
	*(*int32)(unsafe.Add(a, _consts[417])) = b
	Fn25600(m, 82996080, 4)
	a = m.M
	return
}
func Fn11263(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 675692844941312
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn11262(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn11276(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var c, d, a, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 676191061147648
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	h = Fn11274(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = g
	m.G0 = a + 16
	return h
}
func Fn11299(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 673541066326016
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn11296(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn11320(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var c, d, a, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 676637737746432
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	h = Fn11318(m, l0, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = g
	m.G0 = a + 16
	return h
}
func Fn11330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	return
}
func Fn11369(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[418])) = b
	*(*int32)(unsafe.Add(a, _consts[419])) = b
	*(*int32)(unsafe.Add(a, _consts[420])) = b
	*(*int32)(unsafe.Add(a, _consts[421])) = b
	Fn25600(m, 83001824, 4)
	a = m.M
	return
}
func Fn11438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 552264074788864
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[255]))
	g = Fn10689(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn11709(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[422])) = b
	*(*int32)(unsafe.Add(a, _consts[423])) = b
	*(*int32)(unsafe.Add(a, _consts[424])) = b
	*(*int32)(unsafe.Add(a, _consts[425])) = b
	*(*int32)(unsafe.Add(a, _consts[426])) = b
	*(*int32)(unsafe.Add(a, _consts[427])) = b
	Fn25600(m, 83026416, 6)
	a = m.M
	return
}
func Fn11789(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 455811994222592
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn11790(m, l0, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn11791(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 455816289189888
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn11790(m, l0, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn11848(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 43121471651840
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11849(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn11986(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[428])) = b
	*(*int32)(unsafe.Add(a, _consts[429])) = b
	*(*int32)(unsafe.Add(a, _consts[430])) = b
	*(*int32)(unsafe.Add(a, _consts[431])) = b
	*(*int32)(unsafe.Add(a, _consts[432])) = b
	*(*int32)(unsafe.Add(a, _consts[433])) = b
	*(*int32)(unsafe.Add(a, _consts[434])) = b
	*(*int32)(unsafe.Add(a, _consts[435])) = b
	Fn25600(m, 83037360, 8)
	a = m.M
	return
}
func Fn12111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-462) < 5211) & base.B2i32(uint32(a+-498) < 4294967262) & (base.B2i32(uint32(a+-606) < 4294967190) & base.B2i32(uint32(a+-2169) < 4294965735)) & (base.B2i32(uint32(a+-2207) < 4294967272) & base.B2i32(uint32(a+-3847) < 4294965658)) & (base.B2i32(uint32(a+-4677) < 4294966468) & base.B2i32(uint32(a+-5671) < 4294966306))
}
func Fn12165(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[436])) = b
	*(*int32)(unsafe.Add(a, _consts[437])) = b
	*(*int32)(unsafe.Add(a, _consts[438])) = b
	*(*int32)(unsafe.Add(a, _consts[439])) = b
	*(*int32)(unsafe.Add(a, _consts[440])) = b
	Fn25600(m, 83045584, 5)
	a = m.M
	return
}
func Fn12231(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[441])) = b
	*(*int32)(unsafe.Add(a, _consts[442])) = b
	*(*int32)(unsafe.Add(a, _consts[443])) = b
	*(*int32)(unsafe.Add(a, _consts[444])) = b
	*(*int32)(unsafe.Add(a, _consts[445])) = b
	Fn25600(m, 83047760, 5)
	a = m.M
	return
}
func Fn12238(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[446])) = b
	*(*int32)(unsafe.Add(a, _consts[447])) = b
	*(*int32)(unsafe.Add(a, _consts[448])) = b
	*(*int32)(unsafe.Add(a, _consts[449])) = b
	*(*int32)(unsafe.Add(a, _consts[450])) = b
	*(*int32)(unsafe.Add(a, _consts[451])) = b
	*(*int32)(unsafe.Add(a, _consts[452])) = b
	Fn25600(m, 83048816, 7)
	a = m.M
	return
}
func Fn12239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16028817948672
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, _consts[28])) = c
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		m.G0 = b + 16
		return g
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12258(m *base.Module, l0 float64) int32 {
	var a float64
	var d, e, b, f, c, g, h int32
	a = base.F64_mul(l0, float64(255))
	if base.F64_lt(base.F64_abs(a), float64(2.147483648e+09)) == 0 {
		if base.F64_gt(a, float64(0)) != 0 {
			d = 2147483647
		} else {
			d = -2147483648
		}
		if base.F64_ne(a, a) != 0 {
			e = 0
		} else {
			e = d
		}
		b = e
	} else {
		b = base.I32_trunc_sat_f64_s(a)
	}
	f = 0
	if f < b {
		c = b
	} else {
		c = f
	}
	g = 255
	if c < g {
		h = c
	} else {
		h = g
	}
	return h
}
func Fn12276(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[453])) = b
	*(*int32)(unsafe.Add(a, _consts[454])) = b
	*(*int32)(unsafe.Add(a, _consts[455])) = b
	*(*int32)(unsafe.Add(a, _consts[456])) = b
	*(*int32)(unsafe.Add(a, _consts[457])) = b
	*(*int32)(unsafe.Add(a, _consts[458])) = b
	*(*int32)(unsafe.Add(a, _consts[459])) = b
	Fn25600(m, 83050928, 7)
	a = m.M
	return
}
func Fn12297(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[460])) = b
	*(*int32)(unsafe.Add(a, _consts[461])) = b
	*(*int32)(unsafe.Add(a, _consts[462])) = b
	*(*int32)(unsafe.Add(a, _consts[463])) = b
	*(*int32)(unsafe.Add(a, _consts[464])) = b
	*(*int32)(unsafe.Add(a, _consts[465])) = b
	Fn25600(m, 83051792, 6)
	a = m.M
	return
}
func Fn12355(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[466])) = b
	*(*int32)(unsafe.Add(a, _consts[467])) = b
	*(*int32)(unsafe.Add(a, _consts[468])) = b
	*(*int32)(unsafe.Add(a, _consts[469])) = b
	Fn25600(m, 83053920, 4)
	a = m.M
	return
}
func Fn12368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 109835198660608
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn12281(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn12401(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 353716326629376
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn12402(m, l0, l1, l2, l3, float32(1))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn12408(m *base.Module) {
	a := m.M
	var c int32
	var b int64
	c = 0
	b = 0
	*(*int64)(unsafe.Add(a, _consts[470])) = b
	*(*int64)(unsafe.Add(a, _consts[471])) = b
	*(*int64)(unsafe.Add(a, _consts[472])) = b
	*(*int64)(unsafe.Add(a, _consts[473])) = b
	*(*int64)(unsafe.Add(a, _consts[474])) = b
	*(*int32)(unsafe.Add(a, _consts[475])) = c
	*(*int32)(unsafe.Add(a, _consts[476])) = c
	Fn25600(m, 83055900, 2)
	a = m.M
	return
}
func Fn12472(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[477])) = b
	*(*int32)(unsafe.Add(a, _consts[478])) = b
	*(*int32)(unsafe.Add(a, _consts[479])) = b
	*(*int32)(unsafe.Add(a, _consts[480])) = b
	*(*int32)(unsafe.Add(a, _consts[481])) = b
	Fn25600(m, 83060000, 5)
	a = m.M
	return
}
func Fn12514(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[482])) = b
	*(*int32)(unsafe.Add(a, _consts[483])) = b
	*(*int32)(unsafe.Add(a, _consts[484])) = b
	*(*int32)(unsafe.Add(a, _consts[485])) = b
	*(*int32)(unsafe.Add(a, _consts[486])) = b
	*(*int32)(unsafe.Add(a, _consts[487])) = b
	Fn25600(m, 83060576, 6)
	a = m.M
	return
}
func Fn12522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1856) < 5367) & base.B2i32(a&8190 != 1858) & (base.B2i32(uint32(a+-1932) < 4294967258) & base.B2i32(uint32(a+-2040) < 4294967190)) & (base.B2i32(uint32(a+-6763) < 4294962575) & base.B2i32(uint32(a+-7221) < 4294966840))
}
func Fn12524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2040) < 5183) & base.B2i32(uint32(a+-6799) < 4294962539) & (base.B2i32(uint32(a+-7063) < 4294967034) & base.B2i32(uint32(a+-7169) < 4294967192)) & base.B2i32(uint32(a+-7217) < 4294967250)
}
func Fn12545(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[488])) = b
	*(*int32)(unsafe.Add(a, _consts[489])) = b
	*(*int32)(unsafe.Add(a, _consts[490])) = b
	*(*int32)(unsafe.Add(a, _consts[491])) = b
	*(*int32)(unsafe.Add(a, _consts[492])) = b
	*(*int32)(unsafe.Add(a, _consts[493])) = b
	Fn25600(m, 83062336, 6)
	a = m.M
	return
}
func Fn12615(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[494])) = b
	*(*int32)(unsafe.Add(a, _consts[495])) = b
	*(*int32)(unsafe.Add(a, _consts[496])) = b
	*(*int32)(unsafe.Add(a, _consts[497])) = b
	*(*int32)(unsafe.Add(a, _consts[498])) = b
	*(*int32)(unsafe.Add(a, _consts[499])) = b
	*(*int32)(unsafe.Add(a, _consts[500])) = b
	Fn25600(m, 83064640, 7)
	a = m.M
	return
}
func Fn12659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d, e int32
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	return
}
func Fn12908(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 783874481192960
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3704(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn12920(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 784063459753984
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn3704(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13027(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 436287072894976
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83044512)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-4577) < 980) & base.B2i32(uint32(a+-4581) < uint32(b)) & (base.B2i32(uint32(a+-4596) < 4294967291) & base.B2i32(uint32(a+-4603) < 4294967293)) & (base.B2i32(uint32(a+-4607) < uint32(b)) & base.B2i32(uint32(a+-4627) < 4294967278)) & (base.B2i32(uint32(a+-5283) < 4294966642) & base.B2i32(uint32(a+-5537) < 4294967062))
}
func Fn13069(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[501])) = b
	*(*int32)(unsafe.Add(a, _consts[502])) = b
	*(*int32)(unsafe.Add(a, _consts[503])) = b
	*(*int32)(unsafe.Add(a, _consts[504])) = b
	*(*int32)(unsafe.Add(a, _consts[505])) = b
	Fn25600(m, 83082976, 5)
	a = m.M
	return
}
func Fn13146(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, _consts[506]))
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
		if base.B2i32(d&-2 == 2176) == 0 {
			e = *(*int32)(unsafe.Add(a, _consts[506]))
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			g = *(*int32)(unsafe.Add(a, uint32(e+f<<3)+16))
			return base.B2i32(base.B2i32(g&-2 == 2180) != 0)
		}
		return 1
	}
	return 0
}
func Fn13307(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[507])) = b
	*(*uint8)(unsafe.Add(a, _consts[508])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[509])) = b
	*(*int32)(unsafe.Add(a, _consts[510])) = b
	Fn25600(m, 83095772, 3)
	a = m.M
	return
}
func Fn13337(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[511])) = b
	*(*int32)(unsafe.Add(a, _consts[512])) = b
	*(*int32)(unsafe.Add(a, _consts[513])) = b
	*(*int32)(unsafe.Add(a, _consts[514])) = b
	*(*int32)(unsafe.Add(a, _consts[515])) = b
	*(*int32)(unsafe.Add(a, _consts[516])) = b
	Fn25600(m, 83096880, 6)
	a = m.M
	return
}
func Fn13355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 109483011342336
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn13356(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 109594680492032
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn12901(m, l0, l1, l2, l3, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13377(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[517])) = b
	*(*int32)(unsafe.Add(a, _consts[518])) = b
	*(*int32)(unsafe.Add(a, _consts[519])) = b
	*(*int32)(unsafe.Add(a, _consts[520])) = b
	Fn25600(m, 83098736, 4)
	a = m.M
	return
}
func Fn13405(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[521])) = b
	*(*int32)(unsafe.Add(a, _consts[522])) = b
	*(*int32)(unsafe.Add(a, _consts[523])) = b
	*(*int32)(unsafe.Add(a, _consts[524])) = b
	*(*int32)(unsafe.Add(a, _consts[525])) = b
	*(*int32)(unsafe.Add(a, _consts[526])) = b
	*(*int32)(unsafe.Add(a, _consts[527])) = b
	*(*int32)(unsafe.Add(a, _consts[528])) = b
	Fn25600(m, 83100080, 8)
	a = m.M
	return
}
func Fn13413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 123317101002752
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn13414(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13419(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[529])) = b
	*(*int32)(unsafe.Add(a, _consts[530])) = b
	*(*int32)(unsafe.Add(a, _consts[531])) = b
	*(*int32)(unsafe.Add(a, _consts[532])) = b
	*(*int32)(unsafe.Add(a, _consts[533])) = b
	*(*int32)(unsafe.Add(a, _consts[534])) = b
	Fn25600(m, 83100736, 6)
	a = m.M
	return
}
func Fn13434(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[535])) = b
	*(*int32)(unsafe.Add(a, _consts[536])) = b
	*(*int32)(unsafe.Add(a, _consts[537])) = b
	*(*int32)(unsafe.Add(a, _consts[538])) = b
	Fn25600(m, 83101280, 4)
	a = m.M
	return
}
func Fn13439(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 109165183762432
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn13437(m, 12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13467(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	b := m.M
	var c, d int32
	var a float64
	c = *(*int32)(unsafe.Add(b, _consts[539]))
	if l0 == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[540]))
	if l0 != d {
		a = float64(0)
		goto a
	}
	return base.F64_mul(base.F64_sub(l2, l1), float64(0.5))
a:
	return a
b:
	a = base.F64_sub(l2, l1)
	goto a
}
func Fn13470(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[540])) = b
	*(*int32)(unsafe.Add(a, _consts[541])) = b
	*(*int32)(unsafe.Add(a, _consts[539])) = b
	*(*int32)(unsafe.Add(a, _consts[542])) = b
	Fn25600(m, 83103472, 4)
	a = m.M
	return
}
func Fn13473(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[543])) = b
	*(*int32)(unsafe.Add(a, _consts[544])) = b
	*(*int32)(unsafe.Add(a, _consts[545])) = b
	*(*int32)(unsafe.Add(a, _consts[546])) = b
	Fn25600(m, 83103760, 4)
	a = m.M
	return
}
func Fn13474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6953) < 868) & base.B2i32(uint32(a+-7335) < 4294966916) & base.B2i32(uint32(a+-7693) < 4294966940) & (base.B2i32(uint32(a+-7715) < 4294967276) & base.B2i32(uint32(a+-7819) < 4294967194))
}
func Fn13476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 752774623002624
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn12186(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4601) < 2492) & base.B2i32(uint32(a+-6229) < 4294965670) & base.B2i32(uint32(a+-6311) < 4294967218) & (base.B2i32(uint32(a+-6817) < 4294966792) & base.B2i32(uint32(a+-7087) < 4294967028))
}
func Fn13497(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64, l7 float64, l8 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = l8
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = l7
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = l6
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13551(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[547])) = b
	*(*int32)(unsafe.Add(a, _consts[548])) = b
	*(*int32)(unsafe.Add(a, _consts[549])) = b
	*(*int32)(unsafe.Add(a, _consts[550])) = b
	*(*int32)(unsafe.Add(a, _consts[551])) = b
	Fn25600(m, 83107520, 5)
	a = m.M
	return
}
func Fn13568(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[552])) = b
	*(*int32)(unsafe.Add(a, _consts[553])) = b
	*(*int32)(unsafe.Add(a, _consts[554])) = b
	*(*int32)(unsafe.Add(a, _consts[555])) = b
	*(*int32)(unsafe.Add(a, _consts[556])) = b
	*(*int32)(unsafe.Add(a, _consts[557])) = b
	*(*int32)(unsafe.Add(a, _consts[558])) = b
	Fn25600(m, 83108352, 7)
	a = m.M
	return
}
func Fn13571(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[559])) = b
	*(*int32)(unsafe.Add(a, _consts[560])) = b
	*(*int32)(unsafe.Add(a, _consts[561])) = b
	*(*int32)(unsafe.Add(a, _consts[562])) = b
	Fn25600(m, 83108656, 4)
	a = m.M
	return
}
func Fn13618(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 66980014981120
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22911(m, 83103848)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	return
}
func Fn13711(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l3
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return
}
func Fn13712(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = l3
	b = 0
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	g = base.I32_div_s(l0-f, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return
}
func Fn13713(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	return
}
func Fn13806(m *base.Module, l0 int32, l1 float64) float64 {
	d := m.M
	var e, a, f, b, c float64
	e = *(*float64)(unsafe.Add(d, uint32(l0)+16))
	a = float64(1)
	f = *(*float64)(unsafe.Add(d, uint32(l0)+24))
	b = base.F64_div(l1, f)
	c = base.F64_add(base.F64_add(b, b), float64(-1))
	return base.F64_mul(base.F64_mul(e, base.F64_sub(a, base.F64_sqrt(base.F64_sub(a, base.F64_mul(c, c))))), float64(0.5))
}
func Fn13807(m *base.Module, l0 int32, l1 float64) float64 {
	d := m.M
	var e, a, f, b, c float64
	e = *(*float64)(unsafe.Add(d, uint32(l0)+16))
	a = float64(1)
	f = *(*float64)(unsafe.Add(d, uint32(l0)+24))
	b = base.F64_div(l1, f)
	c = base.F64_add(base.F64_add(b, b), float64(-1))
	return base.F64_mul(base.F64_mul(e, base.F64_add(base.F64_sqrt(base.F64_sub(a, base.F64_mul(c, c))), a)), float64(0.5))
}
func Fn13855(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[563])) = b
	*(*int32)(unsafe.Add(a, _consts[564])) = b
	*(*int32)(unsafe.Add(a, _consts[565])) = b
	*(*int32)(unsafe.Add(a, _consts[566])) = b
	Fn25600(m, 83119024, 4)
	a = m.M
	return
}
func Fn13868(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 92345
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn13869(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 32
	return
}
func Fn13907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 347175091437568
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 532262412091392
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn13914(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13923(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-5901) < 878) & base.B2i32(uint32(a+-5905) < uint32(b)) & (base.B2i32(uint32(a+-5911) < uint32(b)) & base.B2i32(uint32(a+-6141) < 4294967068)) & base.B2i32(uint32(a+-6347) < 4294967092) & (base.B2i32(uint32(a+-6353) < 4294967292) & base.B2i32(uint32(a+-6777) < 4294966874))
}
func Fn13937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 218734094450688
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn13938(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13940(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 218738389417984
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn18204(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13947(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 218781339090944
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17627(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13948(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 218785634058240
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn14626(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn13958(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[567])) = b
	*(*int32)(unsafe.Add(a, _consts[568])) = b
	*(*int32)(unsafe.Add(a, _consts[569])) = b
	*(*int32)(unsafe.Add(a, _consts[570])) = b
	*(*uint8)(unsafe.Add(a, _consts[571])) = uint8(b)
	Fn25600(m, 83123552, 4)
	a = m.M
	return
}
func Fn14008(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[572])) = b
	*(*int32)(unsafe.Add(a, _consts[573])) = b
	*(*int32)(unsafe.Add(a, _consts[574])) = b
	*(*int32)(unsafe.Add(a, _consts[575])) = b
	*(*int32)(unsafe.Add(a, _consts[576])) = b
	*(*int32)(unsafe.Add(a, _consts[577])) = b
	Fn25600(m, 83126256, 6)
	a = m.M
	return
}
func Fn14090(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var l, q, f, g, r, s, t, u, b, n, v, h, i, w, x, y float64
	var z, c, o, p float64
	var A, d, B, C, e, D int32
	var j, k int64
	l = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	A = m.G0
	d = A - 16
	m.G0 = d
	j = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(j) {
		if 2146435071 < uint64(j) {
			b = base.F64_sub(l1, l1)
		} else {
			B = Fn25643(m, l1, d)
			a = m.M
			f = *(*float64)(unsafe.Add(a, uint32(d)+8))
			g = *(*float64)(unsafe.Add(a, uint32(d)))
			switch B & 3 {
			default:
				r = Fn25647(m, g, f, 1)
				a = m.M
				b = r
			case 1:
				s = Fn25648(m, g, f)
				a = m.M
				b = s
			case 2:
				t = Fn25647(m, g, f, 1)
				a = m.M
				b = base.F64_neg(t)
			case 3:
				u = Fn25648(m, g, f)
				a = m.M
				b = base.F64_neg(u)
			}
		}
	} else {
		if uint64(j) < 1045430272 {
			b = l1
		} else {
			q = Fn25647(m, l1, float64(0), 0)
			a = m.M
			b = q
		}
	}
	m.G0 = d + 16
	n = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	C = m.G0
	e = C - 16
	m.G0 = e
	k = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(k) {
		if 2146435071 < uint64(k) {
			c = base.F64_sub(l1, l1)
		} else {
			D = Fn25643(m, l1, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch D & 3 {
			default:
				w = Fn25648(m, i, h)
				a = m.M
				c = w
			case 1:
				x = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(x)
			case 2:
				y = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(y)
			case 3:
				z = Fn25647(m, i, h, 1)
				a = m.M
				c = z
			}
		}
	} else {
		if uint64(k) < 1044816030 {
			c = float64(1)
		} else {
			v = Fn25648(m, l1, float64(0))
			a = m.M
			c = v
		}
	}
	m.G0 = e + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_sub(base.F64_mul(n, c), base.F64_mul(b, l))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_sub(base.F64_mul(c, o), base.F64_mul(b, p))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(base.F64_mul(c, l), base.F64_mul(b, n))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_mul(c, p), base.F64_mul(b, o))
	return
}
func Fn14184(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[578])) = b
	*(*int32)(unsafe.Add(a, _consts[579])) = b
	*(*int32)(unsafe.Add(a, _consts[580])) = b
	*(*int32)(unsafe.Add(a, _consts[581])) = b
	Fn25600(m, 83135952, 4)
	a = m.M
	return
}
func Fn14286(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[582])) = b
	*(*int32)(unsafe.Add(a, _consts[583])) = b
	*(*int32)(unsafe.Add(a, _consts[584])) = b
	*(*int32)(unsafe.Add(a, _consts[585])) = b
	Fn25600(m, 83140096, 4)
	a = m.M
	return
}
func Fn14303(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[586])) = b
	*(*int32)(unsafe.Add(a, _consts[587])) = b
	*(*int32)(unsafe.Add(a, _consts[588])) = b
	*(*int32)(unsafe.Add(a, _consts[589])) = b
	Fn25600(m, 83141264, 4)
	a = m.M
	return
}
func Fn14429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 466536527560704
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn14428(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.G0 = b + 16
	return h
}
func Fn14458(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[590])) = b
	*(*int32)(unsafe.Add(a, _consts[591])) = b
	*(*int32)(unsafe.Add(a, _consts[592])) = b
	*(*int32)(unsafe.Add(a, _consts[593])) = b
	*(*int32)(unsafe.Add(a, _consts[594])) = b
	Fn25600(m, 83148496, 5)
	a = m.M
	return
}
func Fn14503(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[595])) = b
	*(*int32)(unsafe.Add(a, _consts[596])) = b
	*(*int32)(unsafe.Add(a, _consts[597])) = b
	*(*int32)(unsafe.Add(a, _consts[598])) = b
	*(*int32)(unsafe.Add(a, _consts[599])) = b
	Fn25600(m, 83150304, 5)
	a = m.M
	return
}
func Fn14585(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[600])) = b
	*(*int32)(unsafe.Add(a, _consts[601])) = b
	*(*int32)(unsafe.Add(a, _consts[602])) = b
	*(*int32)(unsafe.Add(a, _consts[603])) = b
	*(*int32)(unsafe.Add(a, _consts[604])) = b
	Fn25600(m, 83153856, 5)
	a = m.M
	return
}
func Fn14590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2193) < 1530) & base.B2i32(uint32(a+-2241) < 4294967250) & base.B2i32(uint32(a+-3079) < 4294966460) & (base.B2i32(uint32(a+-3653) < 4294966724) & base.B2i32(uint32(a+-3721) < 4294967230))
}
func Fn14632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 41811506626560
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = Fn14633(m, l0, l1, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = h
	m.G0 = a + 16
	return f
}
func Fn14643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 329612970164224
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn14703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 329595790295040
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn14778(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 422057846243328
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn18204(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn14838(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[605])) = b
	*(*int32)(unsafe.Add(a, _consts[606])) = b
	*(*int32)(unsafe.Add(a, _consts[607])) = b
	*(*int32)(unsafe.Add(a, _consts[608])) = b
	*(*int32)(unsafe.Add(a, _consts[609])) = b
	*(*int32)(unsafe.Add(a, _consts[610])) = b
	Fn25600(m, 83167056, 6)
	a = m.M
	return
}
func Fn15045(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 233238199009280
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	g = Fn1928(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn15071(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 32620276613120
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9032(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn15075(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 253875516866560
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17726(m, float64(5))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15080(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 32585916874752
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9032(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn15128(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var b, c float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_gt(l1, b) == 0 {
	} else {
		*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(l1, float64(1))
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	if base.F64_gt(l2, c) == 0 {
	} else {
		*(*float64)(unsafe.Add(a, uint32(l0)+48)) = base.F64_add(l2, float64(1))
	}
	return
}
func Fn15265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 344546571452416
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 343786362241024
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn8460(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15375(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[611])) = b
	*(*int32)(unsafe.Add(a, _consts[612])) = b
	*(*int32)(unsafe.Add(a, _consts[613])) = b
	*(*int32)(unsafe.Add(a, _consts[614])) = b
	*(*int32)(unsafe.Add(a, _consts[615])) = b
	*(*int32)(unsafe.Add(a, _consts[616])) = b
	*(*int32)(unsafe.Add(a, _consts[617])) = b
	*(*int32)(unsafe.Add(a, _consts[618])) = b
	Fn25600(m, 83190960, 8)
	a = m.M
	return
}
func Fn15381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1395) < 3288) & base.B2i32(uint32(a+-2185) < 4294966508) & (base.B2i32(uint32(a+-2239) < 4294967246) & base.B2i32(uint32(a+-2285) < 4294967252)) & (base.B2i32(uint32(a+-3077) < 4294966506) & base.B2i32(uint32(a+-4681) < 4294965694))
}
func Fn15454(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[619])) = b
	*(*int32)(unsafe.Add(a, _consts[620])) = b
	*(*int32)(unsafe.Add(a, _consts[621])) = b
	*(*int32)(unsafe.Add(a, _consts[622])) = b
	*(*int32)(unsafe.Add(a, _consts[623])) = b
	*(*int32)(unsafe.Add(a, _consts[624])) = b
	*(*int32)(unsafe.Add(a, _consts[625])) = b
	Fn25600(m, 83194352, 7)
	a = m.M
	return
}
func Fn15457(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[626])) = b
	*(*int32)(unsafe.Add(a, _consts[627])) = b
	*(*int32)(unsafe.Add(a, _consts[628])) = b
	*(*int32)(unsafe.Add(a, _consts[629])) = b
	Fn25600(m, 83194656, 4)
	a = m.M
	return
}
func Fn15533(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 652405532262400
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22907(m, 82492552, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15643(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[630])) = b
	*(*int32)(unsafe.Add(a, _consts[631])) = b
	*(*int32)(unsafe.Add(a, _consts[632])) = b
	*(*int32)(unsafe.Add(a, _consts[633])) = b
	*(*int32)(unsafe.Add(a, _consts[634])) = b
	*(*int32)(unsafe.Add(a, _consts[635])) = b
	*(*uint8)(unsafe.Add(a, _consts[636])) = uint8(b)
	Fn25600(m, 83202960, 6)
	a = m.M
	return
}
func Fn15692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 682805310783488
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn15776(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 418054936723456
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17726(m, float64(5))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15798(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 455567181086720
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn18204(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15805(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 455610130759680
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17627(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn15937(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[637])) = b
	*(*int32)(unsafe.Add(a, _consts[638])) = b
	*(*int32)(unsafe.Add(a, _consts[639])) = b
	*(*int32)(unsafe.Add(a, _consts[640])) = b
	*(*int32)(unsafe.Add(a, _consts[641])) = b
	*(*int32)(unsafe.Add(a, _consts[642])) = b
	*(*int32)(unsafe.Add(a, _consts[643])) = b
	Fn25600(m, 83222736, 7)
	a = m.M
	return
}
func Fn16026(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[644])) = b
	*(*int32)(unsafe.Add(a, _consts[645])) = b
	*(*int32)(unsafe.Add(a, _consts[646])) = b
	*(*int32)(unsafe.Add(a, _consts[647])) = b
	Fn25600(m, 83223392, 4)
	a = m.M
	return
}
func Fn16124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 float64, l7 int32, l8 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l7
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l8
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	return
}
func Fn16168(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[648])) = b
	*(*int32)(unsafe.Add(a, _consts[649])) = b
	*(*int32)(unsafe.Add(a, _consts[650])) = b
	*(*int32)(unsafe.Add(a, _consts[651])) = b
	*(*int32)(unsafe.Add(a, _consts[652])) = b
	Fn25600(m, 83227904, 5)
	a = m.M
	return
}
func Fn16169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var c, d, e, f, g int32
	var b int64
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	g = base.I32_div_s(l0-f, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(c)
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return
}
func Fn16170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn16175(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[653])) = b
	*(*int32)(unsafe.Add(a, _consts[654])) = b
	*(*int32)(unsafe.Add(a, _consts[655])) = b
	*(*int32)(unsafe.Add(a, _consts[656])) = b
	*(*int32)(unsafe.Add(a, _consts[657])) = b
	Fn25600(m, 83228480, 5)
	a = m.M
	return
}
func Fn16209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l6
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	return
}
func Fn16260(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn16356(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[658])) = b
	*(*int32)(unsafe.Add(a, _consts[659])) = b
	*(*int32)(unsafe.Add(a, _consts[660])) = b
	*(*int32)(unsafe.Add(a, _consts[661])) = b
	Fn25600(m, 83236048, 4)
	a = m.M
	return
}
func Fn16360(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[662])) = b
	*(*int32)(unsafe.Add(a, _consts[663])) = b
	*(*int32)(unsafe.Add(a, _consts[664])) = b
	*(*int32)(unsafe.Add(a, _consts[665])) = b
	*(*int32)(unsafe.Add(a, _consts[666])) = b
	*(*int32)(unsafe.Add(a, _consts[667])) = b
	*(*int32)(unsafe.Add(a, _consts[668])) = b
	Fn25600(m, 83236352, 7)
	a = m.M
	return
}
func Fn16381(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[669])) = b
	*(*int32)(unsafe.Add(a, _consts[670])) = b
	*(*int32)(unsafe.Add(a, _consts[671])) = b
	*(*int32)(unsafe.Add(a, _consts[672])) = b
	*(*int32)(unsafe.Add(a, _consts[673])) = b
	*(*int32)(unsafe.Add(a, _consts[674])) = b
	Fn25600(m, 83239264, 6)
	a = m.M
	return
}
func Fn16492(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[675])) = b
	*(*int32)(unsafe.Add(a, _consts[676])) = b
	*(*int32)(unsafe.Add(a, _consts[677])) = b
	*(*int32)(unsafe.Add(a, _consts[678])) = b
	*(*int32)(unsafe.Add(a, _consts[679])) = b
	Fn25600(m, 83243904, 5)
	a = m.M
	return
}
func Fn16507(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[680])) = b
	*(*int32)(unsafe.Add(a, _consts[681])) = b
	*(*int32)(unsafe.Add(a, _consts[682])) = b
	*(*int32)(unsafe.Add(a, _consts[683])) = b
	*(*int32)(unsafe.Add(a, _consts[684])) = b
	Fn25600(m, 83244480, 5)
	a = m.M
	return
}
func Fn16536(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[685])) = b
	*(*int32)(unsafe.Add(a, _consts[686])) = b
	*(*int32)(unsafe.Add(a, _consts[687])) = b
	*(*int32)(unsafe.Add(a, _consts[688])) = b
	*(*int32)(unsafe.Add(a, _consts[689])) = b
	Fn25600(m, 83245616, 5)
	a = m.M
	return
}
func Fn16562(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[690])) = b
	*(*int32)(unsafe.Add(a, _consts[691])) = b
	*(*int32)(unsafe.Add(a, _consts[692])) = b
	*(*int32)(unsafe.Add(a, _consts[693])) = b
	*(*int32)(unsafe.Add(a, _consts[694])) = b
	*(*int32)(unsafe.Add(a, _consts[695])) = b
	*(*int32)(unsafe.Add(a, _consts[696])) = b
	Fn25600(m, 83246224, 7)
	a = m.M
	return
}
func Fn16567(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[697])) = b
	*(*int32)(unsafe.Add(a, _consts[698])) = b
	*(*int32)(unsafe.Add(a, _consts[699])) = b
	*(*int32)(unsafe.Add(a, _consts[700])) = b
	Fn25600(m, 83246528, 4)
	a = m.M
	return
}
func Fn16571(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[701])) = b
	*(*int32)(unsafe.Add(a, _consts[702])) = b
	*(*int32)(unsafe.Add(a, _consts[703])) = b
	*(*int32)(unsafe.Add(a, _consts[704])) = b
	Fn25600(m, 83246816, 4)
	a = m.M
	return
}
func Fn16605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 247793843175424
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn16601(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return base.B2i32(f != h)
}
func Fn16612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 248103080820736
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn16613(m, l0, l1, l2, l3, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn16621(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 248665721536512
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17726(m, float64(5))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn17231(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[705])) = b
	*(*int32)(unsafe.Add(a, _consts[706])) = b
	*(*int32)(unsafe.Add(a, _consts[707])) = b
	*(*int32)(unsafe.Add(a, _consts[708])) = b
	Fn25600(m, 83266832, 4)
	a = m.M
	return
}
func Fn17335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c, d, e, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn17529(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[709])) = b
	*(*int32)(unsafe.Add(a, _consts[710])) = b
	*(*int32)(unsafe.Add(a, _consts[711])) = b
	*(*int32)(unsafe.Add(a, _consts[712])) = b
	*(*int32)(unsafe.Add(a, _consts[713])) = b
	Fn25600(m, 83276384, 5)
	a = m.M
	return
}
func Fn17534(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[714])) = b
	*(*int32)(unsafe.Add(a, _consts[715])) = b
	*(*int32)(unsafe.Add(a, _consts[716])) = b
	*(*int32)(unsafe.Add(a, _consts[717])) = b
	*(*int32)(unsafe.Add(a, _consts[718])) = b
	*(*int32)(unsafe.Add(a, _consts[719])) = b
	*(*int32)(unsafe.Add(a, _consts[720])) = b
	*(*int32)(unsafe.Add(a, _consts[721])) = b
	Fn25600(m, 83276720, 8)
	a = m.M
	return
}
func Fn17542(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[722])) = b
	*(*int32)(unsafe.Add(a, _consts[723])) = b
	*(*int32)(unsafe.Add(a, _consts[724])) = b
	*(*int32)(unsafe.Add(a, _consts[725])) = b
	*(*int32)(unsafe.Add(a, _consts[726])) = b
	*(*int32)(unsafe.Add(a, _consts[727])) = b
	Fn25600(m, 83277056, 6)
	a = m.M
	return
}
func Fn17580(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[728])) = b
	*(*int32)(unsafe.Add(a, _consts[729])) = b
	*(*int32)(unsafe.Add(a, _consts[730])) = b
	*(*int32)(unsafe.Add(a, _consts[731])) = b
	*(*int32)(unsafe.Add(a, _consts[732])) = b
	Fn25600(m, 83277920, 5)
	a = m.M
	return
}
func Fn17587(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[733])) = b
	*(*int32)(unsafe.Add(a, _consts[734])) = b
	*(*int32)(unsafe.Add(a, _consts[735])) = b
	*(*int32)(unsafe.Add(a, _consts[736])) = b
	*(*int32)(unsafe.Add(a, _consts[737])) = b
	Fn25600(m, 83278496, 5)
	a = m.M
	return
}
func Fn17589(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[738])) = b
	*(*int32)(unsafe.Add(a, _consts[739])) = b
	*(*int32)(unsafe.Add(a, _consts[740])) = b
	*(*int32)(unsafe.Add(a, _consts[741])) = b
	Fn25600(m, 83278544, 4)
	a = m.M
	return
}
func Fn17601(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[742])) = b
	*(*int32)(unsafe.Add(a, _consts[743])) = b
	*(*int32)(unsafe.Add(a, _consts[744])) = b
	*(*int32)(unsafe.Add(a, _consts[745])) = b
	Fn25600(m, 83279184, 4)
	a = m.M
	return
}
func Fn17683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 187063005609984
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn17676(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	if c != 0 {
		d = c
	} else {
		d = l2
	}
	return d
}
func Fn17752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 692048080404480
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn17753(m, l0, l1, l2, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn17754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 692052375371776
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn17753(m, l0, l1, l2, l3, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn17787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, c, g, h, i, j int32
	b = 0
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	c = 2048
	g = base.I32_div_s(l0-f, c)
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	j = base.I32_div_s(l0-i, c)
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	return
}
func Fn17903(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 762386759811072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn17916(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 761051024982016
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn17939(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 760063182503936
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn17503(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn17975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 199943612530688
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17973(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn17976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 199793288675328
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn17974(m, l0, l1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn18122(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[746])) = b
	*(*int32)(unsafe.Add(a, _consts[747])) = b
	*(*int32)(unsafe.Add(a, _consts[748])) = b
	*(*int32)(unsafe.Add(a, _consts[749])) = b
	*(*int32)(unsafe.Add(a, _consts[750])) = b
	Fn25600(m, 83296816, 5)
	a = m.M
	return
}
func Fn18134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 176359947108352
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn18243(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[751])) = b
	*(*int32)(unsafe.Add(a, _consts[752])) = b
	*(*int32)(unsafe.Add(a, _consts[753])) = b
	*(*int32)(unsafe.Add(a, _consts[754])) = b
	Fn25600(m, 83302544, 4)
	a = m.M
	return
}
func Fn18327(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = a & 8190
	return base.B2i32(b != 4968) & (base.B2i32(b != 4956) & (base.B2i32(uint32(a+-4939) < 1664) & base.B2i32(uint32(a+-4944) < 4294967293) & base.B2i32(uint32(a+-4954) < 4294967292))) & (base.B2i32(uint32(a+-6385) < 4294965883) & base.B2i32(uint32(a+-6549) < 4294967134))
}
func Fn18341(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[755])) = b
	*(*int32)(unsafe.Add(a, _consts[756])) = b
	*(*int32)(unsafe.Add(a, _consts[757])) = b
	*(*int32)(unsafe.Add(a, _consts[758])) = b
	*(*int32)(unsafe.Add(a, _consts[759])) = b
	Fn25600(m, 83309120, 5)
	a = m.M
	return
}
func Fn18378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = -9223372034707292160
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18398(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 732807320043520
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn13395(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn18425(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a int32
	var d, e, f, g float64
	c = 0
	d = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	if base.F64_ne(d, float64(0)) != 0 {
		a = c
	} else {
		e = *(*float64)(unsafe.Add(b, uint32(l0)+16))
		if base.F64_ne(e, float64(0)) != 0 {
			a = c
		} else {
			f = *(*float64)(unsafe.Add(b, uint32(l0)+24))
			if base.F64_ne(f, float64(0)) != 0 {
				a = c
			} else {
				g = *(*float64)(unsafe.Add(b, uint32(l0)+32))
				a = base.F64_eq(g, float64(0))
			}
		}
	}
	return a
}
func Fn18428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4616189618054758400
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
}
func Fn18515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 float64, l7 float64) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = l7
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l6
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1844) < 5227) & base.B2i32(uint32(a+-1950) < 4294967194) & base.B2i32(uint32(a+-6821) < 4294962507) & (base.B2i32(uint32(a+-6903) < 4294967216) & base.B2i32(uint32(a+-7069) < 4294967132))
}
func Fn18542(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[760])) = b
	*(*int32)(unsafe.Add(a, _consts[761])) = b
	*(*int32)(unsafe.Add(a, _consts[762])) = b
	*(*int32)(unsafe.Add(a, _consts[763])) = b
	Fn25600(m, 83317168, 4)
	a = m.M
	return
}
func Fn18543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4616189618054758400
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
}
func Fn18562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4616189618054758400
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
}
func Fn18783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	if l4 != 0 {
		b = 12
	} else {
		b = 20
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 742290607833088
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn18404(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn18856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 741809571495936
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn18404(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn18862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 736616956035072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn18404(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn18969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 741912650711040
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn18404(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn19018(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l5
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 4616189618054758400
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l6
	return
}
func Fn19099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 741491743916032
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn18404(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn19236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[506]))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
	if uint32(d+-1409) < 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[506]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(e+f<<3)+16))
	if !(uint32(g+-1427) < 2) {
		return 1
	}
a:
	return 0
}
func Fn19241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, d, j int32
	var k int64
	var c float32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545649825153024
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	k = Fn19240(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))+4))
	d = 255
	c = float32(255)
	Fn25243(m, i, base.F32_div(base.F32_convert_i32_u(int32(uint32(l1)>>16)&d), c), base.F32_div(base.F32_convert_i32_u(int32(uint32(l1)>>8)&d), c), base.F32_div(base.F32_convert_i32_u(l1&d), c), base.F32_div(base.F32_convert_i32_u(int32(uint32(l1)>>24)), c))
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	m.G0 = b + 16
	return
}
func Fn19267(m *base.Module) {
	a := m.M
	var e, f, d, b, g, h, c, i, j, k int32
	var l int64
	_ = e
	e = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 66202625900544
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G0
	c = h - d
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	l = Fn25633(m)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	m.G0 = c + d
	*(*int64)(unsafe.Add(a, _consts[764])) = l
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = k
	m.G0 = b + 16
	return
}
func Fn19283(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[765])) = b
	*(*int32)(unsafe.Add(a, _consts[766])) = b
	*(*int32)(unsafe.Add(a, _consts[767])) = b
	*(*int32)(unsafe.Add(a, _consts[768])) = b
	Fn25600(m, 83353200, 4)
	a = m.M
	return
}
func Fn19323(m *base.Module) {
	a := m.M
	var b int32
	var c int64
	b = 0
	c = 0
	*(*int64)(unsafe.Add(a, _consts[769])) = c
	*(*int64)(unsafe.Add(a, _consts[770])) = c
	*(*int32)(unsafe.Add(a, _consts[771])) = b
	*(*uint8)(unsafe.Add(a, _consts[772])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[773])) = b
	Fn25600(m, 83353748, 2)
	a = m.M
	return
}
func Fn19329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3119) < 3430) & base.B2i32(uint32(a+-3735) < 4294966682) & base.B2i32(uint32(a+-3805) < 4294967228) & (base.B2i32(uint32(a+-5065) < 4294966038) & base.B2i32(uint32(a+-6541) < 4294965822))
}
func Fn19394(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 411724154929152
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn19369(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(f == 117)
}
func Fn19398(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 411711270027264
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn19369(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return base.B2i32(f == 117)
}
func Fn19430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 95197950115840
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn19363(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn19752(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[774])) = b
	*(*int32)(unsafe.Add(a, _consts[775])) = b
	*(*int32)(unsafe.Add(a, _consts[776])) = b
	*(*int32)(unsafe.Add(a, _consts[777])) = b
	*(*int32)(unsafe.Add(a, _consts[778])) = b
	Fn25600(m, 83381520, 5)
	a = m.M
	return
}
func Fn19824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 57861799411712
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn19926(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn19829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 57896159150080
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn19926(m, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn19834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 57917633986560
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[779]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn19844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 58072252809216
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[780]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn19879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 58690728099840
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[781]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn19970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 59536836657152
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[782]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 61370787692544
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[783]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 62337155334144
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[784]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 62358630170624
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[784]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 62461709385728
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[785]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 62968515526656
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[786]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 63698659966976
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, _consts[787]))
	g = Fn19912(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn20552(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[788])) = b
	*(*int32)(unsafe.Add(a, _consts[789])) = b
	*(*int32)(unsafe.Add(a, _consts[790])) = b
	*(*int32)(unsafe.Add(a, _consts[791])) = b
	Fn25600(m, 83417520, 4)
	a = m.M
	return
}
func Fn20682(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[792])) = b
	*(*int32)(unsafe.Add(a, _consts[793])) = b
	*(*int32)(unsafe.Add(a, _consts[794])) = b
	*(*int32)(unsafe.Add(a, _consts[795])) = b
	*(*int32)(unsafe.Add(a, _consts[796])) = b
	Fn25600(m, 83426880, 5)
	a = m.M
	return
}
func Fn20917(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, b, e, f, g int32
	var h float64
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 773948811771904
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = Fn20911(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return h
}
func Fn20979(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[797])) = b
	*(*int32)(unsafe.Add(a, _consts[798])) = b
	*(*int32)(unsafe.Add(a, _consts[799])) = b
	*(*int32)(unsafe.Add(a, _consts[800])) = b
	*(*int32)(unsafe.Add(a, _consts[801])) = b
	*(*int32)(unsafe.Add(a, _consts[802])) = b
	Fn25600(m, 83432992, 6)
	a = m.M
	return
}
func Fn20999(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[803])) = b
	*(*int32)(unsafe.Add(a, _consts[804])) = b
	*(*int32)(unsafe.Add(a, _consts[805])) = b
	*(*int32)(unsafe.Add(a, _consts[806])) = b
	*(*int32)(unsafe.Add(a, _consts[807])) = b
	*(*int32)(unsafe.Add(a, _consts[808])) = b
	*(*int32)(unsafe.Add(a, _consts[809])) = b
	Fn25600(m, 83433552, 7)
	a = m.M
	return
}
func Fn21056(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[810])) = 4562254508917369340
	*(*int32)(unsafe.Add(a, _consts[811])) = b
	*(*int32)(unsafe.Add(a, _consts[812])) = b
	*(*int32)(unsafe.Add(a, _consts[813])) = b
	*(*int32)(unsafe.Add(a, _consts[814])) = b
	*(*int32)(unsafe.Add(a, _consts[815])) = b
	Fn25600(m, 83435520, 5)
	a = m.M
	return
}
func Fn21071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 45728516800512
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21072(m, l0, l1, l2, -1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21121(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[816])) = b
	*(*int32)(unsafe.Add(a, _consts[817])) = b
	*(*int32)(unsafe.Add(a, _consts[818])) = b
	*(*int32)(unsafe.Add(a, _consts[819])) = b
	*(*int32)(unsafe.Add(a, _consts[820])) = b
	Fn25600(m, 83438496, 5)
	a = m.M
	return
}
func Fn21156(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[821])) = b
	*(*int32)(unsafe.Add(a, _consts[822])) = b
	*(*int32)(unsafe.Add(a, _consts[823])) = b
	*(*int32)(unsafe.Add(a, _consts[824])) = b
	*(*int32)(unsafe.Add(a, _consts[825])) = b
	Fn25600(m, 83440192, 5)
	a = m.M
	return
}
func Fn21183(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[826])) = b
	*(*int32)(unsafe.Add(a, _consts[827])) = b
	*(*int32)(unsafe.Add(a, _consts[828])) = b
	*(*int32)(unsafe.Add(a, _consts[829])) = b
	*(*int32)(unsafe.Add(a, _consts[830])) = b
	*(*int32)(unsafe.Add(a, _consts[831])) = b
	Fn25600(m, 83442032, 6)
	a = m.M
	return
}
func Fn21339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 182514635243520
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn21367(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[832])) = b
	*(*int32)(unsafe.Add(a, _consts[833])) = b
	*(*int32)(unsafe.Add(a, _consts[834])) = b
	*(*int32)(unsafe.Add(a, _consts[835])) = b
	*(*int32)(unsafe.Add(a, _consts[836])) = b
	Fn25600(m, 83449776, 5)
	a = m.M
	return
}
func Fn21435(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[837])) = b
	*(*int32)(unsafe.Add(a, _consts[838])) = b
	*(*uint8)(unsafe.Add(a, _consts[839])) = uint8(b)
	*(*uint8)(unsafe.Add(a, _consts[840])) = uint8(b)
	Fn25600(m, 83452820, 2)
	a = m.M
	return
}
func Fn21436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 430420147568640
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1828(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 430424442535936
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21454(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var b, c int64
	var d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1082130432
	c = -4647714812233515008
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	return
}
func Fn21472(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, a int32
	var e, f, g, h, i float32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if 4294967293 < uint32(d+-1) {
		a = 0
	} else {
		c = 1
		e = *(*float32)(unsafe.Add(b, uint32(l0)+40))
		if base.F32_gt(e, float32(0)) != 0 {
			a = c
		} else {
			f = *(*float32)(unsafe.Add(b, uint32(l0)+44))
			if base.F32_gt(f, float32(0)) != 0 {
				a = c
			} else {
				g = *(*float32)(unsafe.Add(b, uint32(l0)+48))
				if base.F32_gt(g, float32(0)) != 0 {
					a = c
				} else {
					h = *(*float32)(unsafe.Add(b, uint32(l0)+52))
					if base.F32_gt(h, float32(0)) != 0 {
						a = c
					} else {
						i = *(*float32)(unsafe.Add(b, uint32(l0)+56))
						a = base.F32_gt(i, float32(0))
					}
				}
			}
		}
	}
	return a
}
func Fn21489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 821459740000256
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 242717191831552
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn21517(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn21527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 242790206275584
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn21517(m, l0, base.I32_extend8_s(l1))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn21528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_, _ = c, f
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 242794501242880
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn21520(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn21530(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[841])) = b
	*(*int32)(unsafe.Add(a, _consts[842])) = b
	*(*int32)(unsafe.Add(a, _consts[843])) = b
	*(*uint8)(unsafe.Add(a, _consts[844])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[845])) = b
	*(*int32)(unsafe.Add(a, _consts[846])) = b
	Fn25600(m, 83457008, 4)
	a = m.M
	return
}
func Fn21631(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[847])) = b
	*(*int32)(unsafe.Add(a, _consts[848])) = b
	*(*int32)(unsafe.Add(a, _consts[849])) = b
	*(*int32)(unsafe.Add(a, _consts[850])) = b
	*(*int32)(unsafe.Add(a, _consts[851])) = b
	*(*int32)(unsafe.Add(a, _consts[852])) = b
	Fn25600(m, 83461392, 6)
	a = m.M
	return
}
func Fn21639(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[853])) = b
	*(*int32)(unsafe.Add(a, _consts[854])) = b
	*(*int32)(unsafe.Add(a, _consts[855])) = b
	*(*int32)(unsafe.Add(a, _consts[856])) = b
	*(*int32)(unsafe.Add(a, _consts[857])) = b
	Fn25600(m, 83461680, 5)
	a = m.M
	return
}
func Fn21654(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[858])) = b
	*(*int32)(unsafe.Add(a, _consts[859])) = b
	*(*int32)(unsafe.Add(a, _consts[860])) = b
	*(*int32)(unsafe.Add(a, _consts[861])) = b
	*(*int32)(unsafe.Add(a, _consts[862])) = b
	Fn25600(m, 83463536, 5)
	a = m.M
	return
}
func Fn21664(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[863])) = b
	*(*int32)(unsafe.Add(a, _consts[864])) = b
	*(*int32)(unsafe.Add(a, _consts[865])) = b
	*(*int32)(unsafe.Add(a, _consts[866])) = b
	Fn25600(m, 83463584, 4)
	a = m.M
	return
}
func Fn21698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 830032494723072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21690(m, l0, c, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21745(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 816610721923072
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21744(m, l0, l1, l2, l3, l4, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(b)
	c = *(*int32)(unsafe.Add(a, _consts[255]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	g = base.I32_div_s(l0-f, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return
}
func Fn21808(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[867])) = b
	*(*int32)(unsafe.Add(a, _consts[868])) = b
	*(*int32)(unsafe.Add(a, _consts[869])) = b
	*(*int32)(unsafe.Add(a, _consts[870])) = b
	*(*int32)(unsafe.Add(a, _consts[871])) = b
	*(*int32)(unsafe.Add(a, _consts[872])) = b
	*(*int32)(unsafe.Add(a, _consts[873])) = b
	Fn25600(m, 83469072, 7)
	a = m.M
	return
}
func Fn21892(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	return
}
func Fn21915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn21921(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 898726201655296
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21872(m, l0, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn21949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = l1
	d = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(c)
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	h = base.I32_div_s(l0-g, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, _consts[28])) = e
	return
}
func Fn21951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(c)
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	g = base.I32_div_s(l0-f, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return
}
func Fn22072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 889251503800320
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn22073(m, l0, l1, l2, c, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn22083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
}
func Fn22095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn22107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 888611553673216
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn22106(m, l0, l1, l2, 1, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn22146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 907921726636032
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21872(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn22164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn22176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = l2
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	g = base.I32_div_s(l0-f, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	return
}
func Fn22195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = c
	return
}
func Fn22208(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[874])) = b
	*(*int32)(unsafe.Add(a, _consts[875])) = b
	*(*int32)(unsafe.Add(a, _consts[876])) = b
	*(*int32)(unsafe.Add(a, _consts[877])) = b
	*(*int32)(unsafe.Add(a, _consts[878])) = b
	*(*int32)(unsafe.Add(a, _consts[879])) = b
	*(*int32)(unsafe.Add(a, _consts[880])) = b
	Fn25600(m, 83488992, 7)
	a = m.M
	return
}
func Fn22229(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[881])) = b
	*(*int32)(unsafe.Add(a, _consts[882])) = b
	*(*int32)(unsafe.Add(a, _consts[883])) = b
	*(*int32)(unsafe.Add(a, _consts[884])) = b
	Fn25600(m, 83489808, 4)
	a = m.M
	return
}
func Fn22260(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 910442872438784
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn22261(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn22262(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 910447167406080
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn22263(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn22281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 863404390612992
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn22302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 860161690304512
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Fn22303(m, f, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = i
	m.G0 = b + 16
	return g
}
func Fn22759(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[885])) = b
	*(*int32)(unsafe.Add(a, _consts[886])) = b
	*(*int32)(unsafe.Add(a, _consts[887])) = b
	*(*int32)(unsafe.Add(a, _consts[888])) = b
	*(*int32)(unsafe.Add(a, _consts[889])) = b
	*(*int32)(unsafe.Add(a, _consts[890])) = b
	*(*int32)(unsafe.Add(a, _consts[891])) = b
	*(*int32)(unsafe.Add(a, _consts[892])) = b
	Fn25600(m, 83509616, 8)
	a = m.M
	return
}
func Fn22775(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[893])) = b
	*(*int32)(unsafe.Add(a, _consts[894])) = b
	*(*int32)(unsafe.Add(a, _consts[895])) = b
	*(*int32)(unsafe.Add(a, _consts[896])) = b
	*(*int32)(unsafe.Add(a, _consts[897])) = b
	*(*int32)(unsafe.Add(a, _consts[898])) = b
	*(*int32)(unsafe.Add(a, _consts[899])) = b
	Fn25600(m, 83510512, 5)
	a = m.M
	return
}
func Fn22797(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, a, d int32
	if 128 <= l0 {
		if 144 <= uint32(l0+-880) {
			b = l0 & 2147483392
			if b != 1024 {
				if b == 7936 {
					c = 89448908
				} else {
					c = 89448912
				}
				a = c
			} else {
				a = 89448904
			}
		} else {
			a = 89448900
		}
	} else {
		a = 89448916
	}
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	return d
}
func Fn22814(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[900])) = b
	*(*int32)(unsafe.Add(a, _consts[901])) = b
	*(*int32)(unsafe.Add(a, _consts[902])) = b
	*(*int32)(unsafe.Add(a, _consts[903])) = b
	*(*int32)(unsafe.Add(a, _consts[904])) = b
	Fn25600(m, 83512352, 5)
	a = m.M
	return
}
func Fn22871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 859925467103232
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn1605(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn22909(m *base.Module) {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[905]))
	b = Fn22908(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[905]))
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), c)
b:
	f = *(*int32)(unsafe.Add(a, _consts[506]))
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(82572704-f) >> 3)
	Fn2126(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn22925(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn22911(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn22908(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
	} else {
		base.MemoryFill(m, b, int32(0), c)
	}
	f = *(*int32)(unsafe.Add(a, _consts[506]))
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(l0-f) >> 3)
	return b
}
func Fn22930(m *base.Module) {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[906]))
	b = Fn22908(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[906]))
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), c)
b:
	f = *(*int32)(unsafe.Add(a, _consts[506]))
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(82572448-f) >> 3)
	Fn1865(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn22925(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn22939(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[907])) = b
	*(*int32)(unsafe.Add(a, _consts[908])) = b
	*(*int32)(unsafe.Add(a, _consts[909])) = b
	*(*int32)(unsafe.Add(a, _consts[910])) = b
	Fn25600(m, 83516608, 4)
	a = m.M
	return
}
func Fn22968(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[911])) = 0
	*(*int32)(unsafe.Add(a, _consts[912])) = b
	*(*int32)(unsafe.Add(a, _consts[913])) = b
	*(*int32)(unsafe.Add(a, _consts[914])) = b
	Fn25600(m, 83519188, 3)
	a = m.M
	return
}
func Fn23072(m *base.Module) int32 {
	a := m.M
	var e, f, b, c, d int32
	_ = e
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	b = *(*int32)(unsafe.Add(a, _consts[915]))
	if b != 0 {
		d = b
	} else {
		c = 83612524
		*(*int32)(unsafe.Add(a, _consts[915])) = c
		d = c
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f
	return d
}
func Fn23101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, g, c, e, h, i, j, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn22907(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 < 2 {
		goto b
	}
	if b < 1 {
		goto b
	}
	c = (d + 15) & -4
	e = b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = Fn23101(m, h, l1+4, l2+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	f = e + -1
	if f != 0 {
		c = c + 4
		e = f
		goto c
	}
b:
	return d
a:
	return 0
}
func Fn23115(m *base.Module) {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[916]))
	b = Fn22908(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[916]))
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), c)
b:
	f = *(*int32)(unsafe.Add(a, _consts[506]))
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(82584184-f) >> 3)
	Fn1959(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn22925(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn23140(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[917])) = b
	Fn23146(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn23147(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn23148(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[918])))
	if f != 0 {
		goto b
	}
	Fn23149(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn23150(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn23143(m *base.Module) {
	a := m.M
	var c, d, C, e, f, o, D, p, q, r, E, g, s, t, F, G int32
	var H, b, h, i, I, J, K, L, N, O, P, Q, R, u, v, S int32
	var w, T, x, j, y, k, z, U, l, A, B, V, n int32
	_, _, _, _ = D, I, L, P
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[919]))
	*(*int32)(unsafe.Add(a, _consts[920])) = d
	*(*int32)(unsafe.Add(a, _consts[921])) = c
	*(*int32)(unsafe.Add(a, _consts[922])) = c
	if d < 1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[923]))
	e = c
	f = C
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto f
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[922])) = o
	*(*int32)(unsafe.Add(a, _consts[920])) = e
g:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[922]))
	if r == q {
		g = q
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	g = E
h:
	if g == 0 {
		goto i
	}
	s = g
j:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 0 {
		goto b
	}
	if uint32(t) < 1073741824 {
		goto k
	}
	F = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[918])))
	if G&255 == F {
		goto b
	}
k:
	H = 0
	b = *(*int32)(unsafe.Add(a, _consts[922]))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, _consts[921]))
	if i == H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
c:
	Fn25628(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[921]))
	if O != b {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[921])) = i
m:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[924]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, _consts[924])) = b
n:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[922]))
	if B == A {
		n = A
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	n = V
o:
	if n != 0 {
		s = n
		goto j
	}
i:
	return
a:
	goto g
f:
	p = e + 1
	if d != p {
		e = p
		f = f + 4
		goto e
	}
	goto a
b:
	R = 0
	u = *(*int32)(unsafe.Add(a, _consts[922]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == R {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[921])) = u
	l = v
d:
	*(*int32)(unsafe.Add(a, _consts[922])) = l
	goto n
l:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[923]))
	K = *(*int32)(unsafe.Add(a, _consts[920]))
	*(*int32)(unsafe.Add(a, uint32(J+K<<2))) = h
	if h != 0 {
		goto c
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[925]))
	*(*int32)(unsafe.Add(a, _consts[925])) = N + -1
	goto c
p:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[921])) = S
	w = *(*int32)(unsafe.Add(a, _consts[920]))
	T = *(*int32)(unsafe.Add(a, _consts[923]))
	x = *(*int32)(unsafe.Add(a, _consts[919]))
	j = w<<2 + T + 4
	y = w
q:
	k = y + 1
	if x <= k {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		j = j + 4
		y = k
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[920])) = k
	l = z
	goto d
r:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[920])) = x
	l = U
	goto d
}
func Fn23145(m *base.Module) {
	a := m.M
	var ba, v, T, w, U, x, V, bb, j, y, W, X, k, bc, bd, Y int32
	var Z, aa, z, be, bf, ab, bg, ac, ad, A, bh, ae, bi, bj, af, bk int32
	var B, ag, bl, ah, bm, bn, bo, bp, l, ai, C, aj, D, ak, al, am int32
	var bq, br, an, bs, bt, E, n, bu, bv, ao, ap, aq, ar, F, as, at int32
	var bw, bx, au, by, av, o, b, aw, bz, bA, bB, ax, bC, e, ay, bD int32
	var bE, bF, f, bG, bH, g, bI, az, aA, c, bJ, bK, aB, bL, h, bM int32
	var bN, bO, p, G, aC, aD, aE, aF, aG, q, H, I, bP, J, K, L int32
	var bQ, bR, bS, aH, bT, bU, aI, aJ, aK, aL, aM, N, i, aN, aO, O int32
	var P, Q, aP, bV, bW, bX, aQ, bY, bZ, aR, aS, aT, aU, b0, aV, aW int32
	var aX, aY, aZ, r, s, d, a0, b1, b2, a1, b3, a2, b4, R, S, a3 int32
	var a4, a5 int32
	var b5, b6, b7, a6, a7, t, b8, u, b9, a8, a9, ca int64
	_, _, _, _, _, _, _ = be, bg, bm, bq, bH, bR, bW
	ba = 0
	b5 = *(*int64)(unsafe.Add(a, _consts[926]))
	b6 = base.I64_div_s(b5, int64(2048))
	v = base.I32_wrap_i64(b6)
	T = 1
	w = *(*int32)(unsafe.Add(a, _consts[104]))
	U = v + -2
	if U < T {
		y = ba
		W = w
		goto e
	}
	x = 0
f:
	V = w + x
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bb & -67372037
	j = x + 4
	if j < U {
		x = j
		goto f
	}
	y = j
	W = w + j
e:
	if v+T <= y {
		goto g
	}
	X = v - y + 1
	k = W
h:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bd = bc & 251
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bd)
	Y = X + -1
	if Y != 0 {
		X = Y
		k = k + 1
		goto h
	}
g:
	Z = *(*int32)(unsafe.Add(a, _consts[927]))
	if Z < 1 {
		goto i
	}
	aa = Z
	z = 0
j:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[928]))
	ab = *(*int32)(unsafe.Add(a, uint32(bf+z<<2)))
	b7 = int64(*(*int32)(unsafe.Add(a, _consts[103])))
	a6 = base.I64_extend_i32_s(ab) - b7
	a7 = 2048
	t = base.I64_div_s(a6, a7)
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(ab)+4)))
	u = base.I64_div_s(a6+b8, a7)
	bg = base.B2i32(u < t)
	if u < t {
		B = aa
		goto k
	}
	ac = base.I32_wrap_i64(t)
	if u < t {
		goto l
	}
	ad = base.I32_wrap_i64(u)
m:
	A = ac
n:
	bh = *(*int32)(unsafe.Add(a, _consts[104]))
	ae = bh + A
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bj = bi | 4
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bj)
	af = A + 1
	if ad+1 != af {
		A = af
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, _consts[927]))
	B = bk
k:
	ag = z + 1
	if ag < B {
		aa = B
		z = ag
		goto j
	}
i:
	bl = 0
	ah = *(*int32)(unsafe.Add(a, _consts[28]))
	if ah == bl {
		goto o
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[929]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[918])))
	l = ah
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ai < 1 {
		goto q
	}
	C = l + 16
	aj = ai + 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(D) < uint32(bo) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if bp&255 != 0 {
		goto s
	}
	if ak&1073741824 != 0 {
		goto d
	}
s:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak | -2147483648
d:
	al = aj + -1
	if 2 <= uint32(al) {
		C = C + 4
		aj = al
		goto r
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am != 0 {
		l = am
		goto p
	}
o:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[929]))
	an = *(*int32)(unsafe.Add(a, uint32(br)))
	b9 = int64(*(*int32)(unsafe.Add(a, _consts[103])))
	a8 = base.I64_extend_i32_s(an) - b9
	if a8 < 1 {
		goto t
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[104]))
	E = bt
	n = bs
u:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(E+n))))
	if bu&2 == 0 {
		ao = E
		goto v
	}
	Fn23173(m, n, an)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[104]))
	ao = bv
v:
	ap = n + 1
	if base.I64_extend_i32_s(ap)<<11 < a8 {
		E = ao
		n = ap
		goto u
	}
t:
	Fn23165(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[930]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar < 1 {
		goto w
	}
	F = aq + 4
	as = ar + 1
x:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	bx = Fn23174(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = bx
	au = as + -1
	if 1 < uint32(au) {
		F = F + 4
		as = au
		goto x
	}
w:
	by = 0
	av = *(*int32)(unsafe.Add(a, _consts[931]))
	if av == by {
		goto y
	}
	o = av
z:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(b) < uint32(aw) {
		e = b
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[926]))
	if uint32(aw+bz) <= uint32(b) {
		e = b
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < bA {
		e = b
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = bB << 1
	if ax == 0 {
		e = b
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	e = bC
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
A:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ay != 0 {
		o = ay
		goto z
	}
y:
	bD = 0
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[918])))
	if bE == bD {
		goto B
	}
	Fn23175(m)
	a = m.M
C:
	Fn23177(m)
	a = m.M
	Fn25625(m)
	a = m.M
	bF = Fn25626(m)
	a = m.M
	if bF == 0 {
		goto D
	}
E:
	f = Fn25626(m)
	a = m.M
	bG = Fn23174(m, f)
	a = m.M
	Fn25627(m, bG)
	a = m.M
	bH = 0
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	bI = *(*int32)(unsafe.Add(a, _consts[926]))
	az = g + bI
	if uint32(f) < uint32(g) {
		goto F
	}
	if uint32(f) < uint32(az) {
		goto c
	}
F:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if -1 < aA {
		goto c
	}
	c = aA<<2 + g
	if c == 0 {
		goto c
	}
	if uint32(c) < uint32(g) {
		h = c
		goto b
	}
	if uint32(az) <= uint32(c) {
		h = c
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < bJ {
		h = c
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = bK << 1
	if aB == 0 {
		h = c
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	h = bL
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(h-g)>>2) | -2147483648
c:
	Fn25628(m)
	a = m.M
	bM = Fn25626(m)
	a = m.M
	if bM != 0 {
		goto E
	}
D:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[103]))
	a9 = *(*int64)(unsafe.Add(a, _consts[926]))
	p = bO + base.I32_wrap_i64(a9)
	ca = base.I64_div_s(a9, int64(2048))
	G = base.I32_wrap_i64(ca)
	aC = 1
	aD = *(*int32)(unsafe.Add(a, _consts[104]))
	aE = G + -2
	if aE < aC {
		i = bN
		aN = aD
		goto G
	}
	aF = 0
	aG = aF
	q = aD
	H = -1
	I = aF
H:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if bP&134744072 == 0 {
		goto I
	}
	J = 0
	K = I
	L = H
J:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	if bQ&8 == 0 {
		goto K
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[103]))
	aH = bS + L
	bT = *(*int32)(unsafe.Add(a, _consts[932]))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(bT+K))))
	aI = aH + 2049
	if uint32(p) < uint32(aI) {
		goto L
	}
	aJ = aI
M:
	Fn23184(m, aH+bU, aJ)
	a = m.M
K:
	aK = J + 1
	if aK != 4 {
		J = aK
		K = K + 2
		L = L + 2048
		goto J
	}
I:
	aL = 4
	aM = q + aL
	N = aG + aL
	if N < aE {
		aG = N
		q = aM
		H = H + 8192
		I = I + 8
		goto H
	}
	i = N
	aN = aM
G:
	if G+aC <= i {
		goto N
	}
	aO = 1
	O = aN
	P = i << (uint(aO) % 32)
	Q = i<<11 + -1
	aP = G - i + aO
O:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bV&8 == 0 {
		goto P
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[103]))
	aQ = bX + Q
	bY = *(*int32)(unsafe.Add(a, _consts[932]))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(bY+P))))
	aR = aQ + 2049
	if uint32(p) < uint32(aR) {
		goto Q
	}
	aS = aR
R:
	Fn23184(m, aQ+bZ, aS)
	a = m.M
P:
	aT = aP + -1
	if aT != 0 {
		O = O + 1
		P = P + 2
		Q = Q + 2048
		aP = aT
		goto O
	}
N:
	Fn23171(m)
	a = m.M
	aU = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[933]))
	*(*int32)(unsafe.Add(a, _consts[933])) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[934]))
	aW = *(*int32)(unsafe.Add(a, _consts[929]))
	aX = aW + b0<<2
	if uint32(aV) < uint32(aX) {
		a5 = aU
		goto S
	}
	aY = 0
	aZ = aV
	r = aW
	s = aX
T:
	d = *(*int32)(unsafe.Add(a, uint32(s+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if uint32(a0) <= uint32(d) {
		R = aY
		S = aZ
		a3 = r
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[935]))
	if uint32(d) < uint32(b1) {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[935])) = d
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	a1 = a0 - d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	Fn25574(m, d, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	b3 = *(*int32)(unsafe.Add(a, _consts[933]))
	a2 = b3 + 1
	*(*int32)(unsafe.Add(a, _consts[933])) = a2
	b4 = *(*int32)(unsafe.Add(a, _consts[934]))
	R = a2
	S = b4
	a3 = r + 4
U:
	a4 = s + 12
	if uint32(a4) <= uint32(S) {
		aY = R
		aZ = S
		r = a3
		s = a4
		goto T
	}
	a5 = R
S:
	*(*int32)(unsafe.Add(a, _consts[927])) = a5
	return
l:
	ad = ac
	goto m
B:
	Fn23176(m)
	a = m.M
	goto C
L:
	aJ = p
	goto M
Q:
	aS = p
	goto R
}
func Fn23148(m *base.Module) {
	a := m.M
	var i, d, b, e, c, f, j, k, g, h int32
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if d == i {
		goto a
	}
	b = d
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 1 {
		goto c
	}
	c = b + 16
	f = e + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn23151(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	g = f + -1
	if 2 <= uint32(g) {
		c = c + 4
		f = g
		goto d
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		b = h
		goto b
	}
a:
	return
e:
	return
}
func Fn23158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, e, b, f, g, n, o, p, h, i, q, c int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if k&240 != 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l < 1 {
		c = d
		goto a
	}
	e = 0
	b = (l1 + 15) & -4
	f = e
	g = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = Fn23152(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	h = o | f
	i = g + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < q {
		b = b + 4
		f = h
		g = i
		goto b
	}
	c = h
a:
	return c
c:
	return 0
}
func Fn23161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, d, h, e, k, l, n, o, i, j, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c == b {
		f = b
		goto a
	}
	g = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if g < 1 {
		f = b
		goto a
	}
	d = g
	h = 0
	e = c + 2
b:
	k = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	l = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	n = Fn23152(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	i = n | h
	j = 65535
	if d&j != 1 {
		d = d + j
		h = i
		e = e + 2
		goto b
	}
	f = i
a:
	return f
c:
	return 0
}
func Fn23166(m *base.Module) {
	a := m.M
	var e, f, d, g, h, b, i, n, o, p, j, q, c, k, l int32
	e = *(*int32)(unsafe.Add(a, _consts[930]))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 1 {
	} else {
		d = e + 4
		g = f + 1
		for {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			b = *(*int32)(unsafe.Add(a, uint32(h)))
			if b != 0 {
				i = *(*int32)(unsafe.Add(a, _consts[103]))
				if uint32(b) < uint32(i) {
					c = b
				} else {
					n = *(*int32)(unsafe.Add(a, _consts[926]))
					if uint32(i+n) <= uint32(b) {
						c = b
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(b)))
						if -1 < o {
							c = b
						} else {
							p = *(*int32)(unsafe.Add(a, uint32(b)+4))
							j = p << 1
							if j == 0 {
								c = b
							} else {
								q = *(*int32)(unsafe.Add(a, uint32(j)+8))
								c = q
							}
						}
					}
				}
				k = c
			} else {
				k = 0
			}
			*(*int32)(unsafe.Add(a, uint32(h))) = k
			l = g + -1
			if 1 < uint32(l) {
				d = d + 4
				g = l
				continue
			}
			break
			break
		}
	}
	return
}
func Fn23174(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, f, g, d, h, a int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, _consts[103]))
		if uint32(l0) < uint32(c) {
			a = l0
		} else {
			e = *(*int32)(unsafe.Add(b, _consts[926]))
			if uint32(c+e) <= uint32(l0) {
				a = l0
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(l0)))
				if -1 < f {
					a = l0
				} else {
					g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
					d = g << 1
					if d == 0 {
						a = l0
					} else {
						h = *(*int32)(unsafe.Add(b, uint32(d)+8))
						a = h
					}
				}
			}
		}
		return a
	}
	return 0
}
func Fn23177(m *base.Module) {
	b := m.M
	var f, a, d, g, h, i, e, j, c int32
	f = 0
	a = *(*int32)(unsafe.Add(b, _consts[936]))
	if a == f {
	} else {
		d = *(*int32)(unsafe.Add(b, _consts[103]))
		if uint32(a) < uint32(d) {
			c = a
		} else {
			g = *(*int32)(unsafe.Add(b, _consts[926]))
			if uint32(d+g) <= uint32(a) {
				c = a
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(a)))
				if -1 < h {
					c = a
				} else {
					i = *(*int32)(unsafe.Add(b, uint32(a)+4))
					e = i << 1
					if e == 0 {
						c = a
					} else {
						j = *(*int32)(unsafe.Add(b, uint32(e)+8))
						c = j
					}
				}
			}
		}
		*(*int32)(unsafe.Add(b, _consts[936])) = c
	}
	return
}
func Fn23285(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[937])) = b
	*(*int32)(unsafe.Add(a, _consts[938])) = b
	*(*int32)(unsafe.Add(a, _consts[939])) = b
	*(*int32)(unsafe.Add(a, _consts[940])) = b
	Fn25600(m, 83632368, 4)
	a = m.M
	return
}
func Fn23445(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[941])) = b
	*(*int32)(unsafe.Add(a, _consts[942])) = b
	*(*int32)(unsafe.Add(a, _consts[943])) = b
	*(*int32)(unsafe.Add(a, _consts[944])) = b
	*(*int32)(unsafe.Add(a, _consts[945])) = b
	Fn25600(m, 83642400, 5)
	a = m.M
	return
}
func Fn23504(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[946])) = b
	*(*int32)(unsafe.Add(a, _consts[947])) = b
	*(*int32)(unsafe.Add(a, _consts[948])) = b
	*(*int32)(unsafe.Add(a, _consts[949])) = b
	Fn25600(m, 83657200, 4)
	a = m.M
	return
}
func Fn23505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 148897926217728
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn23501(m, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn23683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 104144366993408
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn23682(m, l0, l1, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn23829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 113919712559104
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn2270(m, l0, l1, c, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	m.G0 = b + 16
	return
}
func Fn23836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 160880884973568
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = Fn23771(m, a, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = h
	m.G0 = a + 16
	return f
}
func Fn23882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 152733332013056
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if l1 < l0 {
		c = l0
	} else {
		c = l1
	}
	Fn24246(m, base.I64_extend_i32_s(c))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return
}
func Fn24065(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.M
	var c, d, a, e, f int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 148970940661760
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = f
	m.G0 = a + 16
	return base.F64_div(base.F64_mul(l1, float64(3.141592653589793)), float64(180))
}
func Fn24074(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var p, q, b, r, s, t int32
	var g, c, h, d, f, i, j, k, l, n, o, e float64
	_ = p
	p = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 149048250073088
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	s = *(*int32)(unsafe.Add(a, _consts[28]))
	c = base.F64_abs(l1)
	if base.F64_eq(c, g) != 0 {
		e = g
	} else {
		h = math.Float64frombits(uint64(0x7ff0000000000000))
		d = base.F64_abs(l2)
		if base.F64_eq(d, h) != 0 {
			e = h
		} else {
			if base.F64_gt(c, d) != 0 {
				f = c
			} else {
				f = d
			}
			if base.F64_gt(f, float64(3.273390607896142e+150)) != 0 {
				l = float64(2.409919865102884e-181)
				n = base.F64_mul(c, l)
				o = base.F64_mul(d, l)
				e = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))), float64(4.149515568880993e+180))
			} else {
				if base.F64_lt(f, float64(3.054936363499605e-151)) == 0 {
					e = base.F64_sqrt(base.F64_add(base.F64_mul(l1, l1), base.F64_mul(l2, l2)))
				} else {
					i = float64(4.149515568880993e+180)
					j = base.F64_mul(c, i)
					k = base.F64_mul(d, i)
					e = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_mul(j, j), base.F64_mul(k, k))), float64(2.409919865102884e-181))
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = t
	m.G0 = b + 16
	return e
}
func Fn24077(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	b := m.M
	var c, d, a, e, f int32
	_ = c
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 149052545040384
	e = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, _consts[28])) = a
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, _consts[28])) = f
	m.G0 = a + 16
	return base.F64_copysign(l1, l2)
}
func Fn24112(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[950])) = b
	*(*int32)(unsafe.Add(a, _consts[951])) = b
	*(*int32)(unsafe.Add(a, _consts[952])) = b
	*(*int32)(unsafe.Add(a, _consts[953])) = b
	*(*int32)(unsafe.Add(a, _consts[954])) = b
	Fn25600(m, 83682368, 5)
	a = m.M
	return
}
func Fn24208(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, f int32
	var g, i, h, j int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b < 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(c <= d) {
		g = base.I64_extend_i32_u(b)
		i = base.I64_div_s(base.I64_extend_i32_s(d)^-1+(g+base.I64_extend_i32_s(c)), g)
		return i
	}
b:
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e <= f {
		goto b
	}
	h = base.I64_extend_i32_s(b)
	j = base.I64_div_s(base.I64_extend_i32_s(f)+h^-1+base.I64_extend_i32_s(e), 0-h)
	return j
}
func Fn24350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24367(m *base.Module, l0 int64) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 163904541949952
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn24366(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2054(m, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[28])) = j
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn24411(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[955])) = b
	*(*int32)(unsafe.Add(a, _consts[956])) = b
	*(*int32)(unsafe.Add(a, _consts[957])) = b
	*(*int32)(unsafe.Add(a, _consts[958])) = b
	Fn25600(m, 83701216, 4)
	a = m.M
	return
}
func Fn24434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, _consts[506]))
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
		if base.B2i32(d&-2 == 738) == 0 {
			e = *(*int32)(unsafe.Add(a, _consts[506]))
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			g = *(*int32)(unsafe.Add(a, uint32(e+f<<3)+16))
			return base.B2i32(base.B2i32(uint32(g+-2153) < 2) != 0)
		}
		return 1
	}
	return 0
}
func Fn24460(m *base.Module, l0 int32, l1 int32) int32 {
	switch l0 {
	case 0:
		return base.B2i32(l1 == 0)
	case 1:
		return base.B2i32(l1 != 0)
	case 2:
		return int32(uint32(l1) >> 31)
	case 3:
		return base.B2i32(l1 < 1)
	case 4:
		return base.B2i32(0 < l1)
	default:
		return int32(uint32(l1^-1) >> 31)
	}
}
func Fn24622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l3
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24624(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, f, a, e, b int32
	d = 0
	f = *(*int32)(unsafe.Add(c, _consts[28]))
	if l0 == d {
		b = d
		goto a
	}
	a = l0
c:
	if a != l1 {
		goto d
	}
	b = 1
a:
	*(*int32)(unsafe.Add(c, _consts[28])) = f
	return b
b:
	b = 0
	goto a
d:
	e = *(*int32)(unsafe.Add(c, uint32(a)+12))
	if e != 0 {
		a = e
		goto c
	}
	goto b
	goto b
}
func Fn24750(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 469057673363456
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = Fn24749(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[28])) = h
	m.G0 = b + 16
	return f
}
func Fn25011(m *base.Module) {
	a := m.M
	var b int32
	var c int64
	b = 0
	c = 0
	*(*int64)(unsafe.Add(a, _consts[959])) = c
	*(*int64)(unsafe.Add(a, _consts[960])) = c
	*(*int64)(unsafe.Add(a, _consts[961])) = c
	*(*int32)(unsafe.Add(a, _consts[962])) = b
	*(*int32)(unsafe.Add(a, _consts[963])) = b
	*(*int32)(unsafe.Add(a, _consts[964])) = b
	Fn25600(m, 83715668, 3)
	a = m.M
	return
}
func Fn25062(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j int32
	var b float32
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	d = 255
	b = float32(255)
	e = 8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn25379(m, f+e, base.F32_div(base.F32_convert_i32_u(int32(uint32(l1)>>16)&d), b), base.F32_div(base.F32_convert_i32_u(int32(uint32(l1)>>(uint(e)%32))&d), b), base.F32_div(base.F32_convert_i32_u(l1&d), b), base.F32_div(base.F32_convert_i32_u(int32(uint32(l1)>>24)), b))
	a = m.M
	g = Fn25383(m, 0)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn25384(m, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	return
}
func Fn25064(m *base.Module, l0 int64, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var d, u, v, w, e, h, x, y, b, c, z, A, B, C, j, k int32
	var g, i, D, l, f, E, n, F, G, H, o, p, q, r, s, I int32
	var J, t, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X int64
	var Y, Z, aa float32
	d = base.I32_wrap_i64(l0)
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn25242(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h != 0 {
		goto d
	}
	x = Fn25238(m)
	a = m.M
	b = x
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = Fn25383(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = Fn25301(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*float32)(unsafe.Add(a, uint32(c)+64))
	*(*float32)(unsafe.Add(a, uint32(b)+64)) = Y
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if k == j {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g < 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i < g {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	o = k
	p = g
	q = D
	r = 0
g:
	s = p << 2
	if s == 0 {
		goto h
	}
	base.MemoryCopy(m, q+r<<2, o, s)
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I + J
a:
	t = 80
	Fn25409(m, b+t, c+t)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	Z = *(*float32)(unsafe.Add(a, uint32(c)+116))
	*(*float32)(unsafe.Add(a, uint32(b)+116)) = Z
	aa = *(*float32)(unsafe.Add(a, uint32(c)+120))
	*(*float32)(unsafe.Add(a, uint32(b)+120)) = aa
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn25271(m, P, base.F32_demote_f64(l1), base.F32_demote_f64(l2), base.F32_demote_f64(l3), base.F32_demote_f64(l4))
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
		return
	}
c:
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	b = h
	goto e
f:
	if i != 0 {
		goto i
	}
	l = 8
j:
	f = l
k:
	if f < g {
		f = f << 1
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = Fn89(m, E, f<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o = H
	p = G
	q = n
	r = F
	goto g
i:
	l = i
	goto j
}
func Fn25070(m *base.Module, l0 int64, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var b, c, d, e float32
	var f, g, h int32
	b = base.F32_demote_f64(l4)
	c = base.F32_demote_f64(l3)
	d = base.F32_demote_f64(l2)
	e = base.F32_demote_f64(l1)
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	if base.F64_gt(l5, float64(0)) != 0 {
		goto a
	}
	if base.F64_gt(l6, float64(0)) == 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn25398(m, g, e, d, c, b, base.F32_demote_f64(l5), base.F32_demote_f64(l6))
	a = m.M
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn25397(m, h, e, d, c, b)
	a = m.M
	return
}
func Fn25075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, r, h, I, J, K, s, k, t, L, N, u, O, e, P int32
	var Q, R, S, v, T, U, l, g, w, x, V, W, y, n, i, z int32
	var o, p, X, A, B, j, q, Y, C, D, Z, aa, E, ab, ac, F int32
	var c, f, ad, d, G int32
	H = m.G0
	b = H - 16
	m.G0 = b
	r = 2
	if l2 != -1 {
		e = l2
		goto b
	}
	h = 0
	switch r {
	case 0, 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
		e = h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P < Q {
		goto j
	}
	G = 0
k:
	m.G0 = b + 16
	return G
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N == 0 {
		e = h
		goto b
	}
	u = 1
	O = Fn25635(m, l1+u)
	a = m.M
	e = O + u
	goto b
g:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if K == 0 {
		e = h
		goto b
	}
	s = 0
	k = l1 + 2
l:
	t = s + 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if L != 0 {
		s = t
		k = k + 2
		goto l
	}
	e = t
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		e = h
		goto b
	}
	J = Fn44(m, l1+4)
	a = m.M
	e = J + 1
	goto b
m:
	G = 1
	goto k
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch S {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		F = 0
	}
r:
	c = F
c:
	f = 0
	if uint32(c+-8288) < 5 {
		d = f
		goto a
	}
	if uint32(c+-8234) < 5 {
		d = f
		goto a
	}
	if uint32(c+-8203) < 5 {
		d = f
		goto a
	}
	if uint32(c) < 32 {
		d = f
		goto a
	}
	if uint32(c+-127) < 33 {
		d = f
		goto a
	}
	if 4294967055 < uint32(c+-918000) {
		d = f
		goto a
	}
	if c == 65279 {
		d = f
		goto a
	}
	if c&-16 == 65024 {
		d = f
		goto a
	}
	ad = Fn25140(m, R, c)
	a = m.M
	d = ad ^ 1
a:
	if d == 0 {
		goto i
	}
	goto m
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+E<<2)))
	F = ac
	goto r
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z+C<<(uint(D)%32)))))
	c = aa
	goto c
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[965]))))
	V = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[966])))
	if 192 <= uint32(w) {
		goto s
	}
	j = g
	q = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	c = q - V + Y
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v+T))))
	c = U
	goto c
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = W + -1
	if y < g {
		goto t
	}
	n = y
u:
	i = g
	z = x
	o = 0
v:
	if n != i {
		goto w
	}
	j = n
	q = o
	goto d
t:
	n = g
	goto u
e:
	j = p
	q = A
	goto d
w:
	p = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	A = (o + X) << 6
	B = z + -1
	if B&255 != 0 {
		i = p
		z = B
		o = A
		goto v
	}
	goto e
	goto e
}
func Fn25083(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, d, e, f, g int32
	var h int64
	i = 0
	b = *(*int32)(unsafe.Add(a, _consts[967]))
	c = *(*int32)(unsafe.Add(a, _consts[968]))
	if c == i {
	} else {
		d = c << 2
		if d == 0 {
		} else {
			base.MemoryCopy(m, l0, b, d)
		}
	}
	if b == 0 {
	} else {
		h = *(*int64)(unsafe.Add(a, uint32(b+-8)))
		e = base.I32_wrap_i64(h)
		f = int32(1) << (uint(e) % 32)
		Fn86(m, b-f, int32(int64(f)+int64(base.I32_wrap_i64(int64(uint64(h)>>5)))), e)
		a = m.M
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[968])) = g
	*(*int32)(unsafe.Add(a, _consts[967])) = g
	return
}
func Fn25087(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f int32
	var g int64
	h = 0
	b = *(*int32)(unsafe.Add(a, _consts[969]))
	c = *(*int32)(unsafe.Add(a, _consts[970]))
	if c == h {
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, l0, b, c)
		}
	}
	if b == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b+-8)))
		d = base.I32_wrap_i64(g)
		e = int32(1) << (uint(d) % 32)
		Fn86(m, b-e, int32(int64(e)+int64(base.I32_wrap_i64(int64(uint64(g)>>5)))), d)
		a = m.M
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[970])) = f
	*(*int32)(unsafe.Add(a, _consts[969])) = f
	return
}
func Fn25093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, c, l, n, z, o, p, f, A, q, g, d, B, r int32
	var s, h, C, i, D, E, t, u, j, F, G, k, v, H, w, I int32
	var J, K, e int32
	_, _, _, _ = A, D, G, K
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	y = m.G0
	c = y - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch l + -46 {
	case 0:
		goto e
	case 1:
		k = l0
		goto a
	default:
	}
	if l != 0 {
		f = l0
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[971]))
	if p != 0 {
		k = p
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	e = -1
b:
	m.G0 = c + 16
	m.G0 = b + 16
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = Fn25635(m, w)
	a = m.M
	if uint32(H) < uint32(I+1) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = Fn60(m, J, w)
	a = m.M
	e = v
	goto b
a:
	v = Fn25094(m, k, l1, c+12)
	a = m.M
	if v != -1 {
		goto g
	}
	e = -1
	goto b
c:
	A = 0
	q = *(*int32)(unsafe.Add(a, _consts[972]))
	g = *(*int32)(unsafe.Add(a, _consts[971]))
	d = Fn25635(m, g)
	a = m.M
	B = Fn25635(m, f)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	s = base.B2i32(r != 47)
	h = d + B + s + 1
	C = *(*int32)(unsafe.Add(a, _consts[973]))
	if uint32(h) <= uint32(C) {
		t = q
		u = g
		goto i
	}
	i = Fn89(m, q, h)
	a = m.M
	if i == 0 {
		goto f
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[973])) = h
	*(*int32)(unsafe.Add(a, _consts[972])) = i
	E = *(*int32)(unsafe.Add(a, _consts[971]))
	t = i
	u = E
i:
	j = Fn60(m, t, u)
	a = m.M
	if r == 47 {
		goto j
	}
	F = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(F)
j:
	G = Fn60(m, j+d+s, f)
	a = m.M
	k = j
	goto a
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n == 0 {
		goto d
	}
	if n == 47 {
		goto k
	}
	o = 0
l:
	f = l0 + o
	goto c
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if z == 0 {
		goto d
	}
	o = 2
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	e = -1
	goto b
}
func Fn25099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, h, i, j, q, d, k, b, f, l, r, s, n, e, t int32
	var g int32
	var o int64
	_ = t
	p = m.G0
	c = p - 32
	m.G0 = c
	h = Fn26(m, l0, c+8)
	a = m.M
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	d = -1
a:
	m.G0 = c + 32
	if d == -1 {
		g = 0
		goto b
	}
	k = 0
	b = Fn83(m, 40)
	a = m.M
	if b == k {
		n = k
		goto c
	}
	f = Fn83(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto f
	}
	Fn88(m, b)
	a = m.M
	e = 0
d:
	if e != 0 {
		g = e
		goto b
	}
	t = Fn92(m, d)
	a = m.M
	g = 0
b:
	return g
e:
	o = *(*int64)(unsafe.Add(a, uint32(c)+24))
	i = 4
	j = Fn35(m, l0, 1, l1, 2, o&-4194626, o, i, c+i)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = j
		d = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = q
	goto a
c:
	e = n
	goto d
f:
	l = Fn31(m, d, f, 4096, 0, b+28)
	a = m.M
	if l != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn88(m, r)
		a = m.M
		Fn88(m, b)
		a = m.M
		s = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = l
		e = s
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = b
	goto c
}
func Fn25107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, j, d, e, k, h, l, f, n, o, p, i int32
	_ = p
	b = *(*int32)(unsafe.Add(a, _consts[971]))
	if l0 != 0 {
		goto c
	}
	g = 0
d:
	c = g + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	if j != 0 {
		g = c
		goto d
	}
	d = Fn83(m, c)
	a = m.M
	if d == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	e = 0
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(k)
	h = e + 1
	if uint32(h) < uint32(c) {
		e = h
		goto e
	}
a:
	if d != 0 {
		i = d
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	return l
b:
	return i
c:
	f = 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	if n != 0 {
		f = f + 1
		goto f
	}
	if !(uint32(f+1) <= uint32(l1)) {
		o = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = 68
		return o
	}
	p = Fn54(m, l0, b)
	a = m.M
	i = l0
	goto b
}
func Fn25111(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[974]))
	if b != 0 {
		d = b
	} else {
		c = 89449904
		*(*int32)(unsafe.Add(a, _consts[974])) = c
		d = c
	}
	if 76 < uint32(l0) {
		e = 0
	} else {
		e = l0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[975]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Fn25514(m, f+68806348, g)
	a = m.M
	return h
}
func Fn25115(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	c := m.M
	var f, a, b, d int32
	var g, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	b = Fn32(m, l0, l1, l2&255, a+8)
	c = m.M
	if b == 0 {
		g = *(*int64)(unsafe.Add(c, uint32(a)+8))
		e = g
	} else {
		if b == 76 {
			d = 70
		} else {
			d = b
		}
		*(*int32)(unsafe.Add(c, _consts[0])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn25120(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c + -1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
		b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
	return -1
}
func Fn25124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != f {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	g = Fn25123(m, l1, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
	return 0
}
func Fn25140(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, a, b int32
	d = Fn25304(m, l0, l1)
	c = m.M
	e = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if e != 0 {
		goto c
	}
	a = -1
d:
	if 0 < a {
		goto a
	}
	if a != 0 {
		b = 0
		goto b
	}
	if l1 == 32 {
		goto a
	}
	if l1 == 160 {
		goto a
	}
	if l1 == 5760 {
		goto a
	}
	if uint32(l1+-8192) < 11 {
		goto a
	}
	if l1 == 8239 {
		goto a
	}
	if l1 == 8287 {
		b = 1
		goto b
	}
	b = base.B2i32(l1 == 12288)
b:
	return b
a:
	return 1
c:
	f = *(*int32)(unsafe.Add(c, uint32(d)+8))
	a = f
	goto d
}
func Fn25144(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h int32
	d = m.G0
	a = d - 2064
	m.G0 = a
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	f = Fn25136(m, a+16, 2048, 68767740, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if 2047 < f {
		goto a
	}
	c = 0
	Fn25143(m, a+16, c, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = a + 2064
	return
b:
	return
}
func Fn25147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, k, h, a, l, n, o, p, q, r, i, j, e int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == c {
		e = c
		goto a
	}
	d = l1 + 4
	g = f
b:
	k = m.G0
	h = 32
	a = k - h
	m.G0 = a
	Fn45(m, a+16, l0)
	b = m.M
	Fn45(m, a+8, g)
	b = m.M
	l = *(*int32)(unsafe.Add(b, uint32(a)+16))
	n = *(*int32)(unsafe.Add(b, uint32(a)+20))
	o = *(*int32)(unsafe.Add(b, uint32(a)+8))
	p = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn53(m, a+24, l, n, o, p)
	b = m.M
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+28)))
	r = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.G0 = a + h
	if q&1 != 0 {
		goto c
	}
	i = 0
d:
	if i != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if j == 0 {
		e = c
		goto a
	}
	d = d + 4
	g = j
	goto b
a:
	return e
e:
	e = 1
	goto a
c:
	i = l0 + r
	goto d
}
func Fn25160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, a, e, f int32
	b = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	e = Fn25155(m, l0, l1, a+12, b, b, l3)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn25167(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	m.T0[c].(func(*base.Module, int32, int32))(m, b, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	m.T0[c].(func(*base.Module, int32, int32))(m, b, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	m.T0[c].(func(*base.Module, int32, int32))(m, b, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn25178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c int64
	var d, e, f, b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
	c = *(*int64)(unsafe.Add(a, uint32(l0)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+560)) = c + base.I64_extend_i32_u(l2)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if e != f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		}
	}
	if uint32(l1+-1) < 3 {
		b = l1
	} else {
		b = 0
	}
	return b
}
func Fn25187(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+588)))
	if c&8 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if b == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			base.MemoryCopy(m, d, e, b)
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+588))
		*(*int32)(unsafe.Add(a, uint32(l0)+588)) = f & -9
	}
	return
}
func Fn25208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, d, h, e, i, b, j, f int32
	g = l2
	c = l3
	d = l4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = d << 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, e*(c+377))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if b != 0 {
		f = b + e
	} else {
		f = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	return base.B2i32(b != 0)
}
func Fn25243(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var r, c, s, b, d, t, u, v int32
	var e, f, g, h, i, j, k, l, n, o, p, q float32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = r + 8
	e = float32(1)
	if base.F32_gt(l4, e) != 0 {
		f = e
	} else {
		f = l4
	}
	if base.F32_lt(l4, float32(0)) != 0 {
		g = float32(0)
	} else {
		g = f
	}
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = g
	h = float32(1)
	if base.F32_gt(l3, h) != 0 {
		i = h
	} else {
		i = l3
	}
	if base.F32_lt(l3, float32(0)) != 0 {
		j = float32(0)
	} else {
		j = i
	}
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = j
	k = float32(1)
	if base.F32_gt(l2, k) != 0 {
		l = k
	} else {
		l = l2
	}
	if base.F32_lt(l2, float32(0)) != 0 {
		n = float32(0)
	} else {
		n = l
	}
	*(*float32)(unsafe.Add(a, uint32(c)+4)) = n
	o = float32(1)
	if base.F32_gt(l1, o) != 0 {
		p = o
	} else {
		p = l1
	}
	if base.F32_lt(l1, float32(0)) != 0 {
		q = float32(0)
	} else {
		q = p
	}
	*(*float32)(unsafe.Add(a, uint32(c))) = q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
		if d != 1 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if t != 2 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+40))
				Fn25424(m, u)
				a = m.M
			}
			Fn88(m, b)
			a = m.M
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	return
}
func Fn25244(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, f, g, c, d, h, i, j, e, k, l int32
	b = Fn25381(m, 0, l5, l6, l7, l8)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*float32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*float32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+48)) = l1
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = d + -1
		if d != 1 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if h != 2 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)+40))
				Fn25424(m, i)
				a = m.M
			}
			Fn88(m, c)
			a = m.M
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = e + -1
		if e != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if k != 2 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+40))
				Fn25424(m, l)
				a = m.M
			}
			Fn88(m, b)
			a = m.M
		}
	}
	return
}
func Fn25266(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, i, j, e, k, f, g, l int32
	b = l0 + 68
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = 24
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Fn25411(m, b, h, c+d, l0+d, 0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if k == 1 {
		goto b
	}
	g = b
c:
	Fn25210(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
b:
	f = l0 + 40
	Fn25410(m, f, b, e+80)
	a = m.M
	g = f
	goto c
}
func Fn25268(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, i, e, j, f, g, k int32
	b = l0 + 68
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = 24
	Fn25411(m, b, h, c+d, l0+d, c+48, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	if j == 1 {
		goto b
	}
	g = b
c:
	Fn25210(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
b:
	f = l0 + 40
	Fn25410(m, f, b, e+80)
	a = m.M
	g = f
	goto c
}
func Fn25272(m *base.Module, l0 int32, l1 int32, l2 float32, l3 float32) float32 {
	a := m.M
	var b, c, g, h int32
	var d, e, i, f float32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		return float32(0)
	}
	d = float32(0)
	e = *(*float32)(unsafe.Add(a, uint32(b)+116))
	if base.F32_gt(e, d) == 0 {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn25309(m, c, e, l2, l3, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = i
a:
	return f
b:
	return float32(0)
}
func Fn25275(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, h, p, c, q, i, r, s, j, e, t, d, u, k, v int32
	var w, l, f, g, n int32
	_ = o
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = base.B2i32(b == 114)
	if b == 114 {
		h = 67108864
	} else {
		h = 268435456
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	q = Fn49(m, l0)
	a = m.M
	Fn47(m, c+8, l0, q, 43)
	a = m.M
	i = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if r&1 == i {
		j = i
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = l0 + s
	}
	m.G0 = c + 16
	if j != 0 {
		e = 335544320
	} else {
		e = h
	}
	t = m.G0
	d = t - 16
	m.G0 = d
	u = Fn49(m, l0)
	a = m.M
	Fn47(m, d+8, l0, u, 120)
	a = m.M
	k = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if v&1 == k {
		l = k
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(d)+8))
		l = l0 + w
	}
	m.G0 = d + 16
	if l != 0 {
		f = e | 16384
	} else {
		f = e
	}
	if b == 114 {
		g = f
	} else {
		g = f | 4096
	}
	if b == 119 {
		n = g | 32768
	} else {
		n = g
	}
	return n | base.B2i32(b == 97)
}
func Fn25277(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, d, e, h, i, c, j, f int32
	g = m.G0
	a = g - 32
	m.G0 = a
	d = Fn26(m, l0, a+8)
	b = m.M
	if d != 0 {
		c = d
		goto a
	}
	e = 59
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+8)))
	if h != 2 {
		c = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
	if i&36 != 0 {
		c = e
		goto a
	}
	f = 1
b:
	m.G0 = a + 32
	return f
a:
	j = 0
	*(*int32)(unsafe.Add(b, _consts[0])) = c
	f = j
	goto b
}
func Fn25283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, r, g, h, D, s, E, e, F, t, G, i, H, j, k, u int32
	var I, l, v, w, J, K, c, L, d, n, N, O, b, x, P, o int32
	var p, Q, R, S, y, z, T, A, B, U, V, f, W, q int32
	_, _, _, _ = F, R, T, W
	C = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	r = 68805796
	g = 4
d:
	if g != 0 {
		goto e
	}
	s = 0
f:
	if s == 0 {
		E = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = 28
		return E
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = base.B2i32(e == 114)
	if e == 114 {
		goto g
	}
	t = 268435456
h:
	G = Fn58(m, l1, 43)
	a = m.M
	if G != 0 {
		goto i
	}
	i = t
j:
	H = Fn58(m, l1, 120)
	a = m.M
	if H != 0 {
		goto k
	}
	j = i
l:
	if e == 114 {
		goto m
	}
	k = j | 4096
n:
	if e == 119 {
		goto o
	}
	u = k
p:
	I = m.G0
	l = I - 16
	m.G0 = l
	v = Fn25109(m, l0, l+12, 89449876, 89449880, 1)
	a = m.M
	w = -1
	if v != w {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 44
	c = w
r:
	m.G0 = l + 16
	if c < 0 {
		q = 0
		goto a
	}
	L = m.G0
	d = L - 32
	m.G0 = d
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	N = Fn61(m, 68805797, n, 4)
	a = m.M
	if N != 0 {
		goto s
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	f = O
b:
	m.G0 = d + 32
	if f != 0 {
		q = f
		goto a
	}
	W = Fn92(m, c)
	a = m.M
	q = 0
a:
	return q
t:
	s = h
	goto f
e:
	h = r + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != C&255 {
		r = h
		g = g + -1
		goto d
	}
	goto t
g:
	t = 67108864
	goto h
i:
	i = 335544320
	goto j
k:
	j = i | 16384
	goto l
m:
	k = j
	goto n
o:
	u = k | 32768
	goto p
q:
	J = *(*int32)(unsafe.Add(a, _consts[976]))
	K = Fn25095(m, v, J, u|base.B2i32(e == 97))
	a = m.M
	c = K
	goto r
s:
	b = Fn83(m, 1144)
	a = m.M
	if b == 0 {
		f = 0
		goto b
	}
	x = 0
	base.MemoryFill(m, b, x, int32(112))
	P = Fn58(m, l1, 43)
	a = m.M
	if P != 0 {
		p = x
		goto u
	}
	if n == 114 {
		goto v
	}
	o = 4
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = o
u:
	Q = Fn58(m, l1, 101)
	a = m.M
	if Q == 0 {
		y = n
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	R = Fn25276(m, c, 2, d+16)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = S
x:
	if y&255 != 97 {
		B = p
		goto y
	}
	z = Fn25276(m, c, 3, 0)
	a = m.M
	if z&1 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z | 1
	T = Fn25276(m, c, 4, d)
	a = m.M
z:
	A = p | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = A
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	if B&8 != 0 {
		goto c
	}
	U = Fn25277(m, c)
	a = m.M
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 10561
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10560
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 10590
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10559
	V = Fn25281(m, b)
	a = m.M
	f = V
	goto b
v:
	o = 8
	goto w
}
func Fn25310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, n, o, p, q, r, s, t, u float32
	var e, f, v, w, g, x, y, h, i, z, j, A, B, b, C int32
	var k, l int64
	switch l1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
d:
	return
c:
	p = *(*float32)(unsafe.Add(a, uint32(l2)))
	q = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*float32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*float32)(unsafe.Add(a, uint32(l2)+12))
	t = *(*float32)(unsafe.Add(a, uint32(l2)+16))
	u = *(*float32)(unsafe.Add(a, uint32(l2)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto e
	}
	j = 1
	A = Fn25391(m, l0, 0, j)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + j
e:
	b = Fn25391(m, l0, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*float32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*float32)(unsafe.Add(a, uint32(b))) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
	goto d
b:
	n = *(*float32)(unsafe.Add(a, uint32(l2)))
	o = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto f
	}
	g = 1
	x = Fn25391(m, l0, 0, g)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + g
f:
	h = 1
	i = Fn25391(m, l0, h, h)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*float32)(unsafe.Add(a, uint32(i))) = n
	return
a:
	c = *(*float32)(unsafe.Add(a, uint32(l2)))
	d = *(*float32)(unsafe.Add(a, uint32(l2)+4))
	e = 1
	f = Fn25391(m, l0, 0, e)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*float32)(unsafe.Add(a, uint32(f))) = c
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + e
	return
}
func Fn25317(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var h, i, l, n, o, e, p, f float32
	var d, q, j, k, b, r, s, t, g, c, u, v, w, x, y int32
	h = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	if base.F32_ne(i, l) != 0 {
		goto a
	}
	n = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	if base.F32_eq(h, n) != 0 {
		goto b
	}
a:
	d = 0
	Fn25318(m, l0, 2, base.I32_trunc_sat_f32_s(i), base.I32_trunc_sat_f32_s(h), d, d, d, d)
	a = m.M
b:
	o = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	e = base.F32_add(l1, o)
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = e
	p = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	f = base.F32_add(l2, p)
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = f
	q = 1
	j = base.I32_trunc_sat_f32_s(e)
	k = base.I32_trunc_sat_f32_s(f)
	b = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == b {
		goto c
	}
	Fn25321(m, l0, j, k)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y + 1
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = 14
	c = s + t*g
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(q)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*uint16)(unsafe.Add(a, uint32(u+v*g)+8)) = uint16(b)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*uint16)(unsafe.Add(a, uint32(w+x*g)+10)) = uint16(b)
	goto d
}
func Fn25319(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var q, d, e, f, r, g, h, i float32
	var s, j, k, l, n, o, p, t, u, v, c, b, w, x, y, z int32
	var A int32
	q = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	d = base.F32_add(l2, q)
	e = base.F32_add(l4, d)
	f = base.F32_add(l6, e)
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = f
	r = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	g = base.F32_add(l1, r)
	h = base.F32_add(l3, g)
	i = base.F32_add(l5, h)
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = i
	s = 4
	j = base.I32_trunc_sat_f32_s(i)
	k = base.I32_trunc_sat_f32_s(f)
	l = base.I32_trunc_sat_f32_s(g)
	n = base.I32_trunc_sat_f32_s(d)
	o = base.I32_trunc_sat_f32_s(h)
	p = base.I32_trunc_sat_f32_s(e)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		c = 14
		b = u + v*c
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(n)
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
		w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*uint16)(unsafe.Add(a, uint32(w+x*c)+8)) = uint16(o)
		y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*uint16)(unsafe.Add(a, uint32(y+z*c)+10)) = uint16(p)
	} else {
		Fn25321(m, l0, j, k)
		a = m.M
		Fn25321(m, l0, l, n)
		a = m.M
		Fn25321(m, l0, o, p)
		a = m.M
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A + 1
	return
}
func Fn25320(m *base.Module, l0 int32) {
	a := m.M
	var e, f, i, j float32
	var k, g, h, b, l, n, o, d, c, p, q, r, s, t int32
	e = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	if base.F32_ne(f, i) != 0 {
		goto a
	}
	j = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	if base.F32_eq(e, j) != 0 {
		goto b
	}
a:
	k = 2
	g = base.I32_trunc_sat_f32_s(f)
	h = base.I32_trunc_sat_f32_s(e)
	b = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == b {
		goto c
	}
	Fn25321(m, l0, g, h)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t + 1
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = 14
	c = n + o*d
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(k)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*uint16)(unsafe.Add(a, uint32(p+q*d)+8)) = uint16(b)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*uint16)(unsafe.Add(a, uint32(r+s*d)+10)) = uint16(b)
	goto d
}
func Fn25322(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f int32
	a = 0
	b = 31
	c = l1 >> (uint(b) % 32)
	d = l0 >> (uint(b) % 32)
	e = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(l1^c-c)*base.I64_extend_i32_s(l0^d-d)+32768) >> 16))
	if l1^l0 < a {
		f = a - e
	} else {
		f = e
	}
	return f
}
func Fn25324(m *base.Module, l0 int32, l1 int32) int32 {
	var d, a, e, b, c, f, g, h int32
	var i int64
	d = l1 >> 31
	a = l1 ^ d - d
	if 1 <= a {
		e = l0 >> 31
		i = base.I64_div_u_s(base.I64_extend_i32_s(l0^e-e)<<16+base.I64_extend_i32_u(int32(uint32(a)>>1)), base.I64_extend_i32_u(a))
		b = base.I32_wrap_i64(i)
	} else {
		b = 2147483647
	}
	c = 0
	f = l0>>31 | 1
	if l1 < c {
		g = c - f
	} else {
		g = f
	}
	if g < 0 {
		h = c - b
	} else {
		h = b
	}
	return h
}
func Fn25325(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, c, i, j, k, l, n, o, B, p, C, D, q, r, s int32
	var t, E, u, F, G, v, w, x, H, d, e, f, g, h, y, I int32
	var J, K, L, z, A, N, O, Q int32
	P = m.G0
	b = P - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 14408027
	c = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if -2949121 < l0 {
		if l0 < 2949121 {
			v = l0
			w = i
			x = j
		} else {
			r = l0
			t = j
			u = i
			q = r
			s = t
			E = u
			for {
				F = q + -5898240
				G = 0 - E
				if 8847360 < uint32(q) {
					r = F
					t = G
					u = s
					q = r
					s = t
					E = u
					continue
				}
				break
				break
			}
			v = F
			w = s
			x = G
		}
	} else {
		l = l0
		o = i
		p = j
		k = l
		n = o
		B = p
		for {
			C = k + 5898240
			D = 0 - B
			if uint32(k) < 4286119936 {
				l = C
				o = D
				p = n
				k = l
				n = o
				B = p
				continue
			}
			break
			break
		}
		v = C
		w = D
		x = n
	}
	H = 1
	d = v
	e = w
	f = x
	g = H
	h = H
	y = 68944352
	for {
		I = (h + f) >> (uint(g) % 32)
		J = (h + e) >> (uint(g) % 32)
		K = *(*int32)(unsafe.Add(a, uint32(y)))
		if -1 < d {
			L = d - K
			z = I + e
			A = f - J
		} else {
			L = K + d
			z = e - I
			A = J + f
		}
		N = 1
		O = g + N
		if O != 23 {
			d = L
			e = z
			f = A
			g = O
			h = h << (uint(N) % 32)
			y = y + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return (Q + 128) >> 8
}
func Fn25327(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, d, c, j, k, l, n, o, p, C, q, D, E, r, s int32
	var t, u, F, v, G, H, w, x, y, I, e, f, g, h, i, z int32
	var J, K, L, N, A, B, O, P, R int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 14408027
	d = b + 8
	c = 5898240 - l0
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if -2949121 < c {
		if c < 2949121 {
			w = c
			x = j
			y = k
		} else {
			s = c
			u = k
			v = j
			r = s
			t = u
			F = v
			for {
				G = r + -5898240
				H = 0 - F
				if 8847360 < uint32(r) {
					s = G
					u = H
					v = t
					r = s
					t = u
					F = v
					continue
				}
				break
				break
			}
			w = G
			x = t
			y = H
		}
	} else {
		n = c
		p = j
		q = k
		l = n
		o = p
		C = q
		for {
			D = l + 5898240
			E = 0 - C
			if uint32(l) < 4286119936 {
				n = D
				p = E
				q = o
				l = n
				o = p
				C = q
				continue
			}
			break
			break
		}
		w = D
		x = E
		y = o
	}
	I = 1
	e = w
	f = x
	g = y
	h = I
	i = I
	z = 68944352
	for {
		J = (i + g) >> (uint(h) % 32)
		K = (i + f) >> (uint(h) % 32)
		L = *(*int32)(unsafe.Add(a, uint32(z)))
		if -1 < e {
			N = e - L
			A = J + f
			B = g - K
		} else {
			N = L + e
			A = f - J
			B = K + g
		}
		O = 1
		P = h + O
		if P != 23 {
			e = N
			f = A
			g = B
			h = P
			i = i << (uint(O) % 32)
			z = z + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return (R + 128) >> 8
}
func Fn25328(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, b, c, i, j, k, l, n, o, G, p, H, I, q, r, s int32
	var t, J, u, K, L, v, w, x, N, d, e, f, g, h, y, O int32
	var P, Q, R, z, A, S, T, B, C, U, D, V, E, F, W, X int32
	var Y int32
	var aa int64
	Z = m.G0
	b = Z - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 14408027
	c = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if -2949121 < l0 {
		if l0 < 2949121 {
			v = l0
			w = i
			x = j
		} else {
			r = l0
			t = j
			u = i
			q = r
			s = t
			J = u
			for {
				K = q + -5898240
				L = 0 - J
				if 8847360 < uint32(q) {
					r = K
					t = L
					u = s
					q = r
					s = t
					J = u
					continue
				}
				break
				break
			}
			v = K
			w = s
			x = L
		}
	} else {
		l = l0
		o = i
		p = j
		k = l
		n = o
		G = p
		for {
			H = k + 5898240
			I = 0 - G
			if uint32(k) < 4286119936 {
				l = H
				o = I
				p = n
				k = l
				n = o
				G = p
				continue
			}
			break
			break
		}
		v = H
		w = I
		x = n
	}
	N = 1
	d = v
	e = w
	f = x
	g = N
	h = N
	y = 68944352
	for {
		O = (h + f) >> (uint(g) % 32)
		P = (h + e) >> (uint(g) % 32)
		Q = *(*int32)(unsafe.Add(a, uint32(y)))
		if -1 < d {
			R = d - Q
			z = O + e
			A = f - P
		} else {
			R = Q + d
			z = e - O
			A = P + f
		}
		S = 1
		T = g + S
		if T != 23 {
			d = R
			e = z
			f = A
			g = T
			h = h << (uint(S) % 32)
			y = y + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = C >> 31
	D = C ^ U - U
	if 1 <= D {
		V = B >> 31
		aa = base.I64_div_u_s(base.I64_extend_i32_s(B^V-V)<<16+base.I64_extend_i32_u(int32(uint32(D)>>1)), base.I64_extend_i32_u(D))
		E = base.I32_wrap_i64(aa)
	} else {
		E = 2147483647
	}
	F = 0
	W = B>>31 | 1
	if C < F {
		X = F - W
	} else {
		X = W
	}
	if X < 0 {
		Y = F - E
	} else {
		Y = E
	}
	m.G0 = b + 16
	return Y
}
func Fn25335(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, l, h, a, i, j, k, n int32
	b = l1 - l0
	c = -11796479
	if c < b {
		d = b
	} else {
		d = c
	}
	e = l0 + d
	f = base.B2i32(e != l1)
	g = 23592960
	l = base.I32_div_u_s(e-(l1+f), g)
	h = l1 + (l+f)*g
	a = h - l0
	i = 11796480
	if a < i {
		j = a
	} else {
		j = i
	}
	k = h - (l0 + j) + 23592959
	n = base.I32_rem_u_s(k, int32(23592960))
	return n - k + a
}
func Fn25349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l1
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(b)
	c = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l3
	d = 65536
	if d < l4 {
		e = l4
	} else {
		e = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	return
}
func Fn25350(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, h, i, j, d, k, l, e, n, o, p, q int32
	var r, s, t, u, v int64
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		if b == 0 {
		} else {
			r = *(*int64)(unsafe.Add(a, uint32(b+-8)))
			f = base.I32_wrap_i64(r)
			g = int32(1) << (uint(f) % 32)
			Fn86(m, b-g, int32(int64(g)+int64(base.I32_wrap_i64(int64(uint64(r)>>5)))), f)
			a = m.M
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		if c == 0 {
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(c+-8)))
			h = base.I32_wrap_i64(s)
			i = int32(1) << (uint(h) % 32)
			Fn86(m, c-i, int32(int64(i)+int64(base.I32_wrap_i64(int64(uint64(s)>>5)))), h)
			a = m.M
		}
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = -1
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		if d == j {
		} else {
			t = *(*int64)(unsafe.Add(a, uint32(d+-8)))
			k = base.I32_wrap_i64(t)
			l = int32(1) << (uint(k) % 32)
			Fn86(m, d-l, int32(int64(l)+int64(base.I32_wrap_i64(int64(uint64(t)>>5)))), k)
			a = m.M
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if e == 0 {
		} else {
			u = *(*int64)(unsafe.Add(a, uint32(e+-8)))
			n = base.I32_wrap_i64(u)
			o = int32(1) << (uint(n) % 32)
			Fn86(m, e-o, int32(int64(o)+int64(base.I32_wrap_i64(int64(uint64(u)>>5)))), n)
			a = m.M
		}
		if l0 == 0 {
		} else {
			v = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
			p = base.I32_wrap_i64(v)
			q = int32(1) << (uint(p) % 32)
			Fn86(m, l0-q, int32(int64(q)+int64(base.I32_wrap_i64(int64(uint64(v)>>5)))), p)
			a = m.M
		}
	}
	return
}
func Fn25353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, i, j, k, l, n, C, o, e, p, q, r, D, s int32
	var f, E, b, t, u, v, F, G, w, x, H, I, J, K, g, y int32
	var z, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, A, ac, B int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = d - c
	i = -11796479
	if i < h {
		goto b
	}
	j = i
c:
	k = c + j
	l = base.B2i32(k != d)
	n = 23592960
	C = base.I32_div_u_s(k-(d+l), n)
	o = d + (C+l)*n
	e = o - c
	p = 11796480
	if e < p {
		goto d
	}
	q = p
e:
	r = o - (c + q) + 23592959
	D = base.I32_rem_u_s(r, int32(23592960))
	s = D - r + e
	if s == 0 {
		return 0
	}
	f = int32(uint32(s) >> 31)
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	t = f*-11796480 + 5898240
	u = l0 + f*28
	v = u + 64
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn25335(m, F, G)
	a = m.M
	x = base.I32_div_s(w, int32(2))
	if l1 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u)+80)))
	if H&255 == 0 {
		goto a
	}
	if uint32(w+-11763714) < 4271439869 {
		goto a
	}
	Fn25331(m, b+8, x)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = Fn25323(m, I, J, K)
	a = m.M
	if g == 0 {
		goto a
	}
	y = g >> 31
	z = g ^ y - y
	if l1 < z {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z <= L {
		goto f
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25334(m, b, N, O+t)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + T
g:
	A = Fn25354(m, v, b, 0)
	a = m.M
	m.G0 = b + 16
	if A != 0 {
		B = A
		goto h
	}
	ac = Fn25357(m, l0, f^1, l1)
	a = m.M
	B = ac
h:
	return B
b:
	j = h
	goto c
d:
	q = e
	goto e
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = Fn25324(m, V, W)
	a = m.M
	Fn25334(m, b, X, U+(x+t))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + ab
	goto g
}
func Fn25360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, f, d, b, g, n, h, o, i, c, p, q, j, k, r int32
	var s, t int32
	var u, v int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l + 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(f) {
		c = 0
	} else {
		d = f
		for {
			b = d + int32(uint32(d)>>1) + 16
			if uint32(b) < uint32(e) {
				d = b
				continue
			}
			break
			break
		}
		g = -3
		n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = Fn89(m, n, b<<3)
		a = m.M
		if h == 0 {
			c = g
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			i = Fn89(m, o, b)
			a = m.M
			if i == 0 {
				c = g
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
				c = 0
			}
		}
	}
	if c != 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q + j<<3
		u = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(k))) = u
		v = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
		r = 256
		*(*uint16)(unsafe.Add(a, uint32(p+j))) = uint16(r)
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = s + 2
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(t)
	return c
}
func Fn25368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, c, d, p, P, e, q, f, r, s, t, u, v, w, x int32
	var y, z, A, Q, g, h, i, j, B, R, k, C, l, D, E, F int32
	var G, H, I, J, K, L, N, S, n, o, T, U, V, W int32
	O = m.G0
	b = O - 16
	m.G0 = b
	c = l0 + 64
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto d
	}
	p = 0
	z = p
	A = p
e:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(Q)
	g = A
	h = z
a:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	i = l0 + 92
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto f
	}
	B = 0
	L = B
	N = B
g:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(S)
	n = N
	o = L
b:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + U
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + W
	m.G0 = b + 16
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 0
	q = e
	f = P
	r = 1
	s = d
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(t&4 == 0) != r&1 {
		goto i
	}
	g = 0
	h = e
	goto a
j:
	y = 0
	if u == y {
		g = y
		h = e
		goto a
	}
	z = d
	A = w
	goto e
i:
	u = t & 8
	v = int32(uint32(u) >> 3)
	w = q + v
	x = s + -1
	if x != 0 {
		q = w
		f = f + 1
		r = v
		s = x
		goto h
	}
	goto j
f:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = 0
	C = k
	l = R
	D = 1
	E = j
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(F&4 == 0) != D&1 {
		goto l
	}
	n = 0
	o = k
	goto b
c:
	K = 0
	if G == K {
		n = K
		o = k
		goto b
	}
	L = j
	N = I
	goto g
l:
	G = F & 8
	H = int32(uint32(G) >> 3)
	I = C + H
	J = E + -1
	if J != 0 {
		C = I
		l = l + 1
		D = H
		E = J
		goto k
	}
	goto c
	goto c
}
func Fn25373(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var o, b, c int32
	var p, q, h, i, j, k, d, e, f, l, g, n float32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*float32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4575657221408423936
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1065353216
	c = b + 8
	p = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*float32)(unsafe.Add(a, uint32(c)+16))
	i = *(*float32)(unsafe.Add(a, uint32(c)+20))
	j = *(*float32)(unsafe.Add(a, uint32(c)))
	k = *(*float32)(unsafe.Add(a, uint32(c)+4))
	d = *(*float32)(unsafe.Add(a, uint32(l0)))
	e = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*float32)(unsafe.Add(a, uint32(c)+8))
	g = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*float32)(unsafe.Add(a, uint32(c)+12))
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = base.F32_add(base.F32_mul(f, l), base.F32_mul(g, n))
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = base.F32_add(base.F32_mul(d, l), base.F32_mul(e, n))
	*(*float32)(unsafe.Add(a, uint32(l0)+4)) = base.F32_add(base.F32_mul(j, f), base.F32_mul(k, g))
	*(*float32)(unsafe.Add(a, uint32(l0))) = base.F32_add(base.F32_mul(j, d), base.F32_mul(k, e))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(q, base.F32_add(base.F32_mul(f, h), base.F32_mul(g, i)))
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = base.F32_add(p, base.F32_add(base.F32_mul(d, h), base.F32_mul(e, i)))
	m.G0 = b + 32
	return
}
func Fn25375(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var p, b, c int32
	var h int64
	var q, r, i, j, k, l, d, e, f, n, g, o float32
	p = m.G0
	b = p - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = h
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = l1
	c = b + 8
	q = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*float32)(unsafe.Add(a, uint32(c)+16))
	j = *(*float32)(unsafe.Add(a, uint32(c)+20))
	k = *(*float32)(unsafe.Add(a, uint32(c)))
	l = *(*float32)(unsafe.Add(a, uint32(c)+4))
	d = *(*float32)(unsafe.Add(a, uint32(l0)))
	e = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*float32)(unsafe.Add(a, uint32(c)+8))
	g = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*float32)(unsafe.Add(a, uint32(c)+12))
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = base.F32_add(base.F32_mul(f, n), base.F32_mul(g, o))
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = base.F32_add(base.F32_mul(d, n), base.F32_mul(e, o))
	*(*float32)(unsafe.Add(a, uint32(l0)+4)) = base.F32_add(base.F32_mul(k, f), base.F32_mul(l, g))
	*(*float32)(unsafe.Add(a, uint32(l0))) = base.F32_add(base.F32_mul(k, d), base.F32_mul(l, e))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(r, base.F32_add(base.F32_mul(f, i), base.F32_mul(g, j)))
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = base.F32_add(q, base.F32_add(base.F32_mul(d, i), base.F32_mul(e, j)))
	m.G0 = b + 32
	return
}
func Fn25376(m *base.Module, l0 int32, l1 float32) {
	a := m.M
	var q, b, c int32
	var h, i, r, s, j, k, l, n, d, e, f, o, g, p float32
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn25662(m, l1)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn25649(m, l1)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = base.F32_neg(i)
	c = b + 8
	r = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*float32)(unsafe.Add(a, uint32(c)+16))
	k = *(*float32)(unsafe.Add(a, uint32(c)+20))
	l = *(*float32)(unsafe.Add(a, uint32(c)))
	n = *(*float32)(unsafe.Add(a, uint32(c)+4))
	d = *(*float32)(unsafe.Add(a, uint32(l0)))
	e = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*float32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*float32)(unsafe.Add(a, uint32(c)+8))
	g = *(*float32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*float32)(unsafe.Add(a, uint32(c)+12))
	*(*float32)(unsafe.Add(a, uint32(l0)+12)) = base.F32_add(base.F32_mul(f, o), base.F32_mul(g, p))
	*(*float32)(unsafe.Add(a, uint32(l0)+8)) = base.F32_add(base.F32_mul(d, o), base.F32_mul(e, p))
	*(*float32)(unsafe.Add(a, uint32(l0)+4)) = base.F32_add(base.F32_mul(l, f), base.F32_mul(n, g))
	*(*float32)(unsafe.Add(a, uint32(l0))) = base.F32_add(base.F32_mul(l, d), base.F32_mul(n, e))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(s, base.F32_add(base.F32_mul(f, j), base.F32_mul(g, k)))
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = base.F32_add(r, base.F32_add(base.F32_mul(d, j), base.F32_mul(e, k)))
	m.G0 = b + 32
	return
}
func Fn25384(m *base.Module, l0 int32) {
	a := m.M
	var c, h, b, d, e, f int32
	var g int64
	if l0 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + -1
		if c != 1 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if h != 2 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
				if b == 0 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
					if d != 1 {
					} else {
						Fn88(m, b)
						a = m.M
					}
				}
			}
			if l0 == 0 {
			} else {
				g = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
				e = base.I32_wrap_i64(g)
				f = int32(1) << (uint(e) % 32)
				Fn86(m, l0-f, int32(int64(f)+int64(base.I32_wrap_i64(int64(uint64(g)>>5)))), e)
				a = m.M
			}
		}
	}
	return
}
func Fn25387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	var i, j, k, l int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = c + d<<3
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	switch e {
	case 0, 1, 3:
		i = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1))) = i
	case 2:
		j = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1))) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = l
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	return h
}
func Fn25392(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var z, j, d, k, e, A, l, b, B, n, C, o, p, f, D, E int32
	var F, q, r, g, s, h, G, t, c, H, u, I, v, w, i, J int32
	var K, x int32
	var y int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		d = 2
		k = j + d
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e < k {
			if e != 0 {
				l = e
			} else {
				l = 8
			}
			b = l
			for {
				if b < k {
					b = b << 1
					continue
				}
				break
				break
			}
			B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			n = Fn89(m, B, b<<3)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
			C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			o = C
			p = n
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			o = j
			p = A
		}
		f = p + o<<3
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D + d
		E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + 1
		y = 0
		*(*int64)(unsafe.Add(a, uint32(f+8))) = y
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F + 1
	}
	q = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 2
	s = r + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < s {
		if h != 0 {
			t = h
		} else {
			t = 8
		}
		c = t
		for {
			if c < s {
				c = c << 1
				continue
			}
			break
			break
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		u = Fn89(m, H, c<<3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
		I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		v = I
		w = u
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		v = r
		w = G
	}
	i = w + v<<3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J + g
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K + q
	x = i + 8
	*(*float32)(unsafe.Add(a, uint32(x)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(x))) = l1
	return
}
func Fn25395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, s, i, t, d, e, c, N, j, b, k, u, l, n, v, o int32
	var w, x, f, y, z, A, B, C, D, E, F, p, g, O, G, P int32
	var q, h int32
	var r, H, I, J, K int64
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = L + l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s <= i {
		goto c
	}
	if i != 0 {
		goto d
	}
	t = 8
e:
	d = t
f:
	if d < s {
		d = d << 1
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = d << 3
	if c != 0 {
		goto g
	}
	Fn88(m, e)
	a = m.M
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
c:
	return
d:
	t = i
	goto e
g:
	if e == 0 {
		N = Fn83(m, c)
		a = m.M
		h = N
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	j = base.I32_wrap_i64(r)
	b = int32(1) << (uint(j) % 32)
	k = int32(int64(b) + int64(c))
	u = k + 4
	if uint32(u) < uint32(k) {
		goto h
	}
	l = u
i:
	if uint32(b) < uint32(l) {
		goto j
	}
	n = b
k:
	v = e - b
	o = base.I32_wrap_i64(int64(uint64(r) >> 5))
	w = int32(int64(b) + int64(o))
	x = w + 4
	if uint32(b) < uint32(x) {
		goto l
	}
	f = b
m:
	if 32768 < uint32(f) {
		goto n
	}
	y = base.I32_clz(n + -1)
	if y == 0 {
		goto b
	}
	H = 1
	z = 32
	I = 65535
	if base.I32_wrap_i64(H<<(uint(base.I64_extend_i32_u(z-base.I32_clz(f+-1))&I)%64)) != base.I32_wrap_i64(H<<(uint(base.I64_extend_i32_u(z-y)&I)%64)) {
		goto b
	}
o:
	q = int32(int64(v) + int64(b))
p:
	*(*int64)(unsafe.Add(a, uint32(q+-8))) = r&31 | base.I64_extend_i32_u(c)<<5
	h = q
	goto a
h:
	l = -1
	goto i
j:
	n = l
	goto k
b:
	E = Fn84(m, k, j)
	a = m.M
	if E == 0 {
		goto q
	}
	F = int32(int64(E) + int64(b))
	if uint32(c) < uint32(o) {
		goto r
	}
	p = o
s:
	if p == 0 {
		goto t
	}
	g = 0
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(O)
	G = g + 1
	if uint32(G) < uint32(p) {
		g = G
		goto u
	}
t:
	Fn86(m, v, w, j)
	a = m.M
	q = F
	goto p
n:
	J = 1
	A = 32
	B = 65539
	C = 16
	D = -1
	K = 65535
	if base.I32_wrap_i64(J<<(uint(base.I64_extend_i32_u(A-base.I32_clz(int32(uint32(f+B)>>(uint(C)%32))+D))&K)%64)) == base.I32_wrap_i64(J<<(uint(base.I64_extend_i32_u(A-base.I32_clz(int32(uint32(n+B)>>(uint(C)%32))+D))&K)%64)) {
		goto o
	}
	goto b
l:
	f = x
	goto m
q:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	h = P
	goto a
r:
	p = c
	goto s
}
func Fn25405(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, g, f, h, c, n, o, p int32
	var d int64
	e = Fn84(m, 52, 4)
	a = m.M
	if e == 0 {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[0])) = 48
		b = i
	} else {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(36))<<5 | 4
		b = e + 16
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = l + (j<<5 + k)
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g <= f {
	} else {
		if f != 0 {
			h = f
		} else {
			h = 8
		}
		c = h
		for {
			if c < g {
				c = c << 1
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(a, uint32(b)+24))
		o = Fn89(m, n, c<<3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	}
	Fn25402(m, l0, l1, l2, l3, 10594, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return 0
	}
	return b
}
func Fn25417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, g, e, h, a, c int32
	d = 0
	if uint32(l0+-32768) < 4294934529 {
		c = d
	} else {
		if uint32(l1+-32768) < 4294934529 {
			c = d
		} else {
			f = l0 << 2
			g = f * l1
			e = Fn84(m, g+36, 4)
			b = m.M
			if e == 0 {
				h = 0
				*(*int32)(unsafe.Add(b, _consts[0])) = 48
				a = h
			} else {
				*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(g+20)<<5 | 4
				a = e + 16
			}
			if a == 0 {
				c = d
			} else {
				*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
				*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
				*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
				*(*int32)(unsafe.Add(b, uint32(a))) = 1
				*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 20
				c = a
			}
		}
	}
	return c
}
func Fn25430(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, b, i, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if uint32(c) < uint32(e) {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto b
	}
	d = 0
c:
	return d & 255
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = b + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = i
	goto c
b:
	Fn25418(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		b = h
		goto a
	}
	return 0
}
func Fn25432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, b, c, o, d, p, q, g, e, h, r, i, j, k int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= f {
		i = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = l
	c = n
c:
	if int32(uint32(c)>>(uint(b)%32)) == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32(j) >> (uint(l1) % 32))
	k = -1
	return j & int32(int64(k<<(uint(l1)%32))^int64(k))
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) <= uint32(d) {
		g = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = q
e:
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	h = int32(int64(g<<(uint(b)%32)) | int64(c))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	if e < 25 {
		b = e
		c = h
		goto c
	}
	goto a
	goto a
}
func Fn25442(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h int32
	a = Fn25430(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn25430(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn25430(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn25430(m, l0)
	h = m.ExcPending
	if h == 0 {
		return g<<24 | e<<16 | (a | c<<8)
	}
a:
	return 0
}
func Fn25443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, e, c, d, f, a int32
	b = 0
	if l1|l0 < b {
		a = b
		goto a
	}
	if l1 == 0 {
		goto b
	}
	e = base.I32_div_u_s(int32(2147483647), l1)
	if e < l0 {
		a = b
		goto a
	}
b:
	c = 0
	d = l1 * l0
	if l2|d < c {
		a = c
		goto a
	}
	if l2 == 0 {
		goto c
	}
	f = base.I32_div_u_s(int32(2147483647), l2)
	if f < d {
		a = c
		goto a
	}
c:
	a = base.B2i32(d*l2 <= l3^2147483647)
a:
	return a
}
func Fn25445(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f int32
	a = 1431655765
	b = int32(uint32(l0)>>1)&a + l0&a
	c = 858993459
	d = int32(uint32(b)>>2)&c + b&c
	e = (int32(uint32(d)>>4) + d) & 252645135
	f = int32(uint32(e)>>8) + e
	return (int32(uint32(f)>>16) + f) & 63
}
func Fn25446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, c, h, i, j, k, l, n, e, o, f, g int32
	b = l1
	d = l2
	c = l3
b:
	h = Fn25430(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(h)
	j = Fn25430(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(j)
	l = Fn25430(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	o = e - base.B2i32(c != e)
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	f = -1
	g = d + f
	if g != 0 {
		b = b + 4
		d = g
		c = c + f
		goto b
	}
	return
a:
	return
}
func Fn25452(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	var g int64
	c = Fn25430(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn25430(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 80 {
		goto b
	}
	if 253 < uint32((e+-55)&255) {
		b = 1
		goto c
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = g
	b = 0
c:
	return b
a:
	return 0
}
func Fn25454(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	var g, h int64
	c = Fn25484(m, l0, 68806246)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = g
	if c != 0 {
		b = 1
		goto b
	}
	e = Fn25484(m, l0, 68806258)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = h
	b = e
b:
	return b
a:
	return 0
}
func Fn25465(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, i, j, d, k, e int32
	b = 255
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[977]))))
	if c != b {
		f = 255
		*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[977]))) = uint8(f)
		return c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn25430(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 255 {
		e = b
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn25430(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 255 {
		goto c
	}
	e = d
b:
	return e
a:
	return 0
}
func Fn25467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, h, e, f, c, i, g, b int32
	a = 0
	if l1|l0 < a {
		b = a
		goto a
	}
	if l1 == 0 {
		goto b
	}
	h = base.I32_div_u_s(int32(2147483647), l1)
	if h < l0 {
		b = a
		goto a
	}
b:
	e = l1 * l0
	if l2^2147483647 < e {
		b = a
		goto a
	}
	f = e + l2
	c = Fn84(m, f+16, 4)
	d = m.M
	if c == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(d, uint32(c)+8)) = base.I64_extend_i32_u(f)<<5 | 4
	g = c + 16
d:
	b = g
a:
	return b
c:
	i = 0
	*(*int32)(unsafe.Add(d, _consts[0])) = 48
	g = i
	goto d
}
func Fn25473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var a, b, h, c, d, e, f int32
	if l3 < 1 {
	} else {
		a = 0
		b = l0
		for {
			if l4 < 1 {
			} else {
				h = int32(*(*uint8)(unsafe.Add(g, uint32(l1+a))))
				c = b
				d = l4
				for {
					*(*uint8)(unsafe.Add(g, uint32(c))) = uint8(h)
					e = d + -1
					if e != 0 {
						c = c + 1
						d = e
						continue
					}
					break
					break
				}
			}
			f = a + 1
			if f != l3 {
				a = f
				b = b + l4
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var a, b, f, c, i, j, g, k, d, h int32
	if l3 < 1 {
	} else {
		a = l1
		b = l2
		f = l3
		c = l0
		for {
			i = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
			j = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
			g = 2
			k = int32(uint32(i+j*3+g) >> (uint(g) % 32))
			*(*uint8)(unsafe.Add(e, uint32(c))) = uint8(k)
			d = 1
			h = f + -1
			if h != 0 {
				a = a + d
				b = b + d
				f = h
				c = c + d
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25479(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[978])))
	if b < c {
		e = c
		goto a
	}
	Fn25470(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[978])))
	if d < 1 {
		g = b
		goto c
	}
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[978]))) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[979])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[979]))) = f << 1
	g = f & -2147483648
c:
	return g
b:
	return 0
}
func Fn25484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	var i int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		goto a
	}
	b = l1
b:
	e = Fn25430(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if e != g {
		goto d
	}
	c = b + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 0 {
		b = c
		goto b
	}
a:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = i
	return 1
d:
	return 0
c:
	return 0
}
func Fn25487(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, f, e, g, a, c, h, i, j int32
	d = Fn25430(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	e = Fn25430(m, l0)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = 31
		c = 255
		h = base.I32_div_u_s(d&a*c, a)
		*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(h)
		i = base.I32_div_u_s(int32(uint32(e)>>2)&a*c, a)
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(i)
		j = base.I32_div_u_s(int32(uint32(d|e<<8)>>5)&a*c, a)
		*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(j)
		return
	}
a:
	return
}
func Fn25500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e int32
	if l0 < 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[980]))
		if d <= l0 {
		} else {
			b = l0 * 12
			c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[981])))
			if c == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[982])))
				base.MemoryCopy(m, l1, e, c)
			}
		}
	}
	return
}
func Fn25502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var c, h, d, i, e, f, b, a int32
	c = 0
	if l1 < 1 {
		a = c
	} else {
		if l0 < 0 {
			a = c
		} else {
			h = 0
			d = *(*int32)(unsafe.Add(g, _consts[983]))
			if d == h {
				a = c
			} else {
				i = 0
				e = *(*int32)(unsafe.Add(g, _consts[984]))
				if uint32(e) <= uint32(l0) {
					a = i
				} else {
					f = e - l0
					if uint32(f) < uint32(l1) {
						b = f
					} else {
						b = l1
					}
					if b == 0 {
						a = b
					} else {
						base.MemoryCopy(m, l2, d+l0, b)
						a = b
					}
				}
			}
		}
	}
	return a
}
func Fn25505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, h, a, d, f, i, c, j, g int32
	if !(1 <= l1) {
		return 0
	}
a:
	e = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	d = Fn30(m, e, a+8, 1, a+4)
	b = m.M
	if d == e {
		goto b
	}
	if d == 76 {
		goto c
	}
	f = d
d:
	*(*int32)(unsafe.Add(b, _consts[0])) = f
	c = -1
e:
	m.G0 = a + 16
	if -1 < c {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if j == 27 {
		goto a
	}
	return -2
f:
	if c != 0 {
		goto g
	}
	g = -1
h:
	return g
b:
	i = *(*int32)(unsafe.Add(b, uint32(a)+4))
	c = i
	goto e
c:
	f = 8
	goto d
g:
	g = c
	goto h
}
func Fn25507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, j, a, f, h, k, e, l, i, g int32
	if !(1 <= l2) {
		return 0
	}
	c = l1
	d = l2
b:
	j = m.G0
	a = j - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	f = Fn33(m, l0, a+8, 1, a+4)
	b = m.M
	if f == 0 {
		goto c
	}
	if f == 76 {
		goto d
	}
	h = f
e:
	*(*int32)(unsafe.Add(b, _consts[0])) = h
	e = -1
f:
	m.G0 = a + 16
	if -1 < e {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if l == 27 {
		i = c
		g = d
		goto a
	}
	return -1
h:
	return 0
a:
	if 0 < g {
		c = i
		d = g
		goto b
	}
	goto h
g:
	i = c + e
	g = d - e
	goto a
c:
	k = *(*int32)(unsafe.Add(b, uint32(a)+4))
	e = k
	goto f
d:
	h = 8
	goto e
}
func Fn25512(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, f, a, g int32
	var d, h, e int64
	_ = g
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	d = 1000000000
	g = Fn25(m, c, d, a+8)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+8))
	e = base.I64_div_u_s(h, d)
	if l0 == c {
	} else {
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
	}
	m.G0 = a + 16
	return e
}
func Fn25518(m *base.Module) {
	b := m.M
	var d, a, e, f int32
	var c, g, h int64
	_, _ = e, f
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	c = 1000000000
	e = Fn25(m, 0, c, a+8)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+8))
	h = base.I64_div_u_s(g, c)
	m.G0 = a + 16
	*(*int64)(unsafe.Add(b, _consts[985])) = base.I64_extend_i32_u(base.I32_wrap_i64(h))
	f = Fn25516(m, 6, 68806271)
	b = m.M
	return
}
func Fn25519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, j, g, b, c, k, l, n, h, i int32
	d = 1
	if d < l0 {
		goto b
	}
	e = d
c:
	f = Fn25608(m, e+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l0 < 2 {
		goto d
	}
	g = l0 + -1
	b = l1 + 4
	c = (f + 15) & -4
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = Fn25619(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	h = 4
	i = g + -1
	if i != 0 {
		g = i
		b = b + h
		c = c + h
		goto e
	}
d:
	return f
b:
	e = l0
	goto c
a:
	return 0
}
func Fn25524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, b, j, c, d, f, g, k, h int32
	i = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = i - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if e < 1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = l0 + 12
		d = j
		f = e
		for {
			g = d + 4
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
			h = f + -1
			if h != 0 {
				c = c + 1
				d = g
				f = h
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, b, j, c, d, f, g, k, h int32
	i = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = i - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if e < 1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = (l0 + 13) & -2
		d = j
		f = e
		for {
			g = d + 4
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
			h = f + -1
			if h != 0 {
				c = c + 2
				d = g
				f = h
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, b, j, c, d, f, g, k, h int32
	i = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = i - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if e < 1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = (l0 + 13) & -2
		d = j
		f = e
		for {
			g = d + 4
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
			h = f + -1
			if h != 0 {
				c = c + 2
				d = g
				f = h
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, c, d, f, g, h, l, i int32
	j = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if e < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = (l0 + 15) & -4
		d = k
		f = e
		for {
			g = 4
			h = d + g
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			i = f + -1
			if i != 0 {
				c = c + g
				d = h
				f = i
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, b, e, f, g, h int32
	var j int64
	i = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i-16)+12)) = l1
	if c < 1 {
	} else {
		d = l1
		b = (l0 + 19) & -8
		e = c
		for {
			f = (d + 7) & -8
			j = *(*int64)(unsafe.Add(a, uint32(f)))
			*(*int64)(unsafe.Add(a, uint32(b))) = j
			g = 8
			h = e + -1
			if h != 0 {
				d = f + g
				b = b + g
				e = h
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, b, e, f, g, h int32
	var j float64
	i = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i-16)+12)) = l1
	if c < 1 {
	} else {
		d = l1
		b = (l0 + 19) & -8
		e = c
		for {
			f = (d + 7) & -8
			j = *(*float64)(unsafe.Add(a, uint32(f)))
			*(*float64)(unsafe.Add(a, uint32(b))) = j
			g = 8
			h = e + -1
			if h != 0 {
				d = f + g
				b = b + g
				e = h
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn25538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, Z, t, u, v, w, i, x, j, y, z, k, A, B int64
	var C, D, E, F, G, c, H, aa, d, l, I, ab, e, n, J, ac int32
	var f, K, b, o, L, N, O, p, P, g, Q, ad, q, R, S, T int32
	var U, h, ae, V, W, af, X, r, ag, Y int32
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(s+-67908586878892801) < 18310926899920143615 {
		goto b
	}
	C = l1 + 32
	D = l1 + 36
	E = l1 + 40
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
c:
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
d:
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 82483420
e:
	Z = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	t = s + Z
	F = -1
	if uint64(t+-67908586878892801) < 18310926899920143615 {
		r = F
		goto a
	}
	u = t + -951868800
	v = 86400
	w = base.I64_div_s(u, v)
	i = u - w*v
	x = 63
	j = i>>(uint(x)%64) + w
	y = 146097
	z = base.I64_div_s(j, y)
	k = j - z*y
	G = base.I32_wrap_i64(k)
	if k < 0 {
		goto f
	}
	c = G
g:
	H = 36524
	aa = base.I32_div_u_s(c, H)
	if uint32(c+-146096) < uint32(H) {
		goto h
	}
	d = aa
i:
	l = d*-36524 + c
	I = 1461
	ab = base.I32_div_s(l, I)
	if uint32(l+-36525) < uint32(I) {
		goto j
	}
	e = ab
k:
	n = e*-1461 + l
	J = 365
	ac = base.I32_div_s(n, J)
	if uint32(n+-1460) < uint32(J) {
		goto l
	}
	f = ac
m:
	K = 31
	A = base.I64_rem_s(j+3, int64(7))
	b = f*-365 + n
	if b < K {
		g = 0
		Q = b
		goto n
	}
	o = 0
	L = K
	N = b
o:
	O = o + 1
	p = N - L
	P = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[986]))))
	if P <= p {
		o = O
		L = P
		N = p
		goto o
	}
	g = O
	Q = p
n:
	ad = base.B2i32(9 < uint32(g))
	B = (k>>(uint(x)%64)+z)*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(ad)
	if uint64(B+-2147483548) < 18446744069414584320 {
		r = F
		goto a
	}
	q = 0
	if b < 306 {
		goto p
	}
	R = b + -306
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R
	S = base.I32_wrap_i64(A)
	if A < 0 {
		goto r
	}
	T = S
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + 1
	U = base.I32_wrap_i64(i)
	if i < 0 {
		goto t
	}
	h = U
u:
	ae = base.I32_div_u_s(h, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(B) + 100
	V = 60
	W = base.I32_div_u_s(h, V)
	af = base.I32_rem_u_s(W, V)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = af
	if 9 < uint32(g) {
		goto v
	}
	X = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = X + g
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - W*60
	r = 0
a:
	if -1 < r {
		Y = l1
		goto x
	}
b:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 61
	Y = ag
x:
	return Y
f:
	c = G + 146097
	goto g
h:
	d = 3
	goto i
j:
	e = 24
	goto k
l:
	f = 3
	goto m
p:
	R = b + base.B2i32(f == q)&(base.B2i32(d == q)|base.B2i32(e != q)) + 59
	goto q
r:
	T = S + 7
	goto s
t:
	h = U + 86400
	goto u
v:
	X = -10
	goto w
}
func Fn25545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, _consts[974]))
	if b != 0 {
		d = b
	} else {
		c = 89449904
		*(*int32)(unsafe.Add(a, _consts[974])) = c
		d = c
	}
	e = Fn25544(m, l0, l1, l2, l3, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn25546(m *base.Module) {
	a := m.M
	var j, k, d, b, f, l, c, n, o, g, p int32
	var h, q, r, s, t, u, i, e, v int64
	j = 0
	k = m.G0
	d = 48
	b = k - d
	m.G0 = b
	base.MemoryFill(m, b, j, d)
	f = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 70
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	l = m.G0
	c = l - d
	m.G0 = c
	h = Fn25533(m, b)
	a = m.M
	n = Fn25534(m, h, c)
	a = m.M
	if f < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 61
	i = -1
b:
	m.G0 = c + 48
	*(*int64)(unsafe.Add(a, _consts[987])) = i
	o = 98524888
	e = *(*int64)(unsafe.Add(a, _consts[987]))
	if uint64(e+-67908586878892801) < 18310926899920143615 {
		goto c
	}
	g = 0
	Fn25535(m, e, g, 98524920, 98524924, g, 98524928)
	a = m.M
	v = int64(*(*int32)(unsafe.Add(a, _consts[988])))
	p = Fn25534(m, e+v, o)
	a = m.M
	if -1 < p {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 61
d:
	m.G0 = b + 48
	return
a:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 82483420
	i = h
	goto b
}
func Fn25553(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, k, b, e, t, c, l, d, n, o, f, g, h, p, i, q int32
	var j, r, u int32
	s = m.G0
	k = 16
	b = s - k
	m.G0 = b
	e = 68806223
	t = m.G0
	c = t - k
	m.G0 = c
	l = Fn25635(m, e)
	a = m.M
	d = Fn25617(m, e, l)
	a = m.M
	n = 1
	o = Fn83(m, d<<(uint(n)%32)+4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if d < n {
		goto a
	}
	f = e
	g = l
	h = o
	p = d
b:
	i = Fn25613(m, h, f, g, c+8)
	a = m.M
	if i == -1 {
		goto a
	}
	q = 0
	if q < i {
		goto c
	}
	j = q
d:
	r = p + -1
	if r != 0 {
		f = f + j
		g = g - j
		h = h + 2
		p = r
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return u
c:
	j = i
	goto d
}
func Fn25556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, d, w, i, b, f, j, e, x, k, l, n, g, y int32
	var z, h, o, p, A, B, C, q, r, s, D int32
	var t int64
	u = m.G0
	c = u - 144
	m.G0 = c
	v = m.G0
	d = v - 16
	m.G0 = d
	w = Fn25616(m, l0, l1)
	a = m.M
	i = 1
	b = Fn83(m, w+i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l1 < i {
		g = b
		goto a
	}
	f = l0
	j = l1
	e = b
b:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	k = Fn25611(m, e, x, d+8)
	a = m.M
	if k == -1 {
		g = e
		goto a
	}
	l = e + k
	n = j + -1
	if n != 0 {
		f = f + 2
		j = n
		e = l
		goto b
	}
	g = l
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	m.G0 = d + 16
	z = m.G0
	h = z - 16
	m.G0 = h
	o = Fn25109(m, b, h+12, 89449876, 89449880, 1)
	a = m.M
	p = -1
	if o != p {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 44
	q = p
d:
	m.G0 = h + 16
	if b == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	r = base.I32_wrap_i64(t)
	s = int32(1) << (uint(r) % 32)
	Fn86(m, b-s, int32(int64(s)+int64(base.I32_wrap_i64(int64(uint64(t)>>5)))), r)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	return base.B2i32(q == 0) & base.B2i32(D&61440 != 16384)
c:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[976]))
	C = Fn25097(m, o, B, c, A)
	a = m.M
	q = C
	goto d
}
func Fn25557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, d, w, i, b, f, j, e, x, k, l, n, g, y int32
	var z, h, o, p, A, B, C, q, r, s, D int32
	var t int64
	u = m.G0
	c = u - 144
	m.G0 = c
	v = m.G0
	d = v - 16
	m.G0 = d
	w = Fn25616(m, l0, l1)
	a = m.M
	i = 1
	b = Fn83(m, w+i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l1 < i {
		g = b
		goto a
	}
	f = l0
	j = l1
	e = b
b:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	k = Fn25611(m, e, x, d+8)
	a = m.M
	if k == -1 {
		g = e
		goto a
	}
	l = e + k
	n = j + -1
	if n != 0 {
		f = f + 2
		j = n
		e = l
		goto b
	}
	g = l
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	m.G0 = d + 16
	z = m.G0
	h = z - 16
	m.G0 = h
	o = Fn25109(m, b, h+12, 89449876, 89449880, 1)
	a = m.M
	p = -1
	if o != p {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 44
	q = p
d:
	m.G0 = h + 16
	if b == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	r = base.I32_wrap_i64(t)
	s = int32(1) << (uint(r) % 32)
	Fn86(m, b-s, int32(int64(s)+int64(base.I32_wrap_i64(int64(uint64(t)>>5)))), r)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 144
	return base.B2i32(q == 0) & base.B2i32(D&61440 == 16384)
c:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[976]))
	C = Fn25097(m, o, B, c, A)
	a = m.M
	q = C
	goto d
}
func Fn25559(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var v, c, w, d, x, i, b, f, j, e, y, k, l, n, g, z int32
	var A, h, o, p, B, C, D, q, r, s int32
	var t, E, F, u int64
	var G float64
	v = m.G0
	c = v - 144
	m.G0 = c
	w = m.G0
	d = w - 16
	m.G0 = d
	x = Fn25616(m, l0, l1)
	a = m.M
	i = 1
	b = Fn83(m, x+i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l1 < i {
		g = b
		goto a
	}
	f = l0
	j = l1
	e = b
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	k = Fn25611(m, e, y, d+8)
	a = m.M
	if k == -1 {
		g = e
		goto a
	}
	l = e + k
	n = j + -1
	if n != 0 {
		f = f + 2
		j = n
		e = l
		goto b
	}
	g = l
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	m.G0 = d + 16
	A = m.G0
	h = A - 16
	m.G0 = h
	o = Fn25109(m, b, h+12, 89449876, 89449880, 1)
	a = m.M
	p = -1
	if o != p {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 44
	q = p
d:
	m.G0 = h + 16
	if b == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	r = base.I32_wrap_i64(t)
	s = int32(1) << (uint(r) % 32)
	Fn86(m, b-s, int32(int64(s)+int64(base.I32_wrap_i64(int64(uint64(t)>>5)))), r)
	a = m.M
e:
	if q != 0 {
		u = 0
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(c)+88))
	F = *(*int64)(unsafe.Add(a, _consts[987]))
	G = Fn25539(m, E, F)
	a = m.M
	u = base.I64_trunc_sat_f64_s(base.F64_mul(G, float64(1000)))
f:
	m.G0 = c + 144
	return u
c:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[976]))
	D = Fn25097(m, o, C, c, B)
	a = m.M
	q = D
	goto d
}
func Fn25560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, z, j, b, f, k, e, A, l, n, o, g, B, p, C int32
	var D, E, q, F, h, r, G, i, c, s, t, H, I, J, K, u int32
	var L, N, v, w int32
	var x int64
	_, _, _ = G, J, L
	y = m.G0
	d = y - 16
	m.G0 = d
	z = Fn25616(m, l0, l1)
	a = m.M
	j = 1
	b = Fn83(m, z+j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l1 < j {
		g = b
		goto b
	}
	f = l0
	k = l1
	e = b
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	l = Fn25611(m, e, A, d+8)
	a = m.M
	if l == -1 {
		g = e
		goto b
	}
	n = e + l
	o = k + -1
	if o != 0 {
		f = f + 2
		k = o
		e = n
		goto d
	}
	g = n
b:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	m.G0 = d + 16
	p = 68767909
	C = int32(*(*int8)(unsafe.Add(a, _consts[989])))
	D = Fn61(m, 68805797, C, 4)
	a = m.M
	if D != 0 {
		goto e
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	c = E
f:
	if b == 0 {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	s = base.I32_wrap_i64(x)
	t = int32(1) << (uint(s) % 32)
	Fn86(m, b-t, int32(int64(t)+int64(base.I32_wrap_i64(int64(uint64(x)>>5)))), s)
	a = m.M
g:
	if c != 0 {
		goto h
	}
	return 0
e:
	q = 0
	F = Fn25275(m, p)
	a = m.M
	h = Fn25101(m, b, F)
	a = m.M
	if h < q {
		i = q
		goto c
	}
	r = Fn25282(m, h, p)
	a = m.M
	if r != 0 {
		i = r
		goto c
	}
	G = Fn92(m, h)
	a = m.M
	i = 0
c:
	c = i
	goto f
h:
	H = Fn25284(m, c, 0, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	J = Fn25288(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
i:
	u = Fn25285(m, c)
	a = m.M
	L = Fn25288(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	if v < u {
		goto j
	}
	w = v
k:
	return w
a:
	return 0
j:
	w = u
	goto k
}
func Fn25561(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var w, c, x, j, b, f, k, d, y, l, n, o, g, z, p, A int32
	var e, B, C, D, q, E, h, r, F, i, s, t, u int32
	var v int64
	_ = F
	w = m.G0
	c = w - 16
	m.G0 = c
	x = Fn25616(m, l0, l1)
	a = m.M
	j = 1
	b = Fn83(m, x+j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l1 < j {
		g = b
		goto a
	}
	f = l0
	k = l1
	d = b
c:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	l = Fn25611(m, d, y, c+8)
	a = m.M
	if l == -1 {
		g = d
		goto a
	}
	n = d + l
	o = k + -1
	if o != 0 {
		f = f + 2
		k = o
		d = n
		goto c
	}
	g = n
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	m.G0 = c + 16
	p = l2 + -1
	if 6 < uint32(p) {
		e = 68806271
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[990])))
	e = A
d:
	B = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	C = Fn61(m, 68805797, B, 4)
	a = m.M
	if C != 0 {
		goto e
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	s = D
f:
	if b == 0 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	t = base.I32_wrap_i64(v)
	u = int32(1) << (uint(t) % 32)
	Fn86(m, b-u, int32(int64(u)+int64(base.I32_wrap_i64(int64(uint64(v)>>5)))), t)
	a = m.M
g:
	return base.I64_extend_i32_s(s)
e:
	q = 0
	E = Fn25275(m, e)
	a = m.M
	h = Fn25101(m, b, E)
	a = m.M
	if h < q {
		i = q
		goto b
	}
	r = Fn25282(m, h, e)
	a = m.M
	if r != 0 {
		i = r
		goto b
	}
	F = Fn92(m, h)
	a = m.M
	i = 0
b:
	s = i
	goto f
}
func Fn25588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, d, l, n, H, I, h, J, o, K, b, p, L, q int32
	var r, N, s, t, c, e, i, u, v, O, P, f, Q, w, g, R int32
	var x, y, z, A, S, B, T, C, D, j, U, k int32
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10560
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = m.G0
	d = G - 32
	m.G0 = d
	l = Fn26(m, F, d+8)
	a = m.M
	if l != 0 {
		h = l
		goto a
	}
	n = 59
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 2 {
		h = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if I&36 != 0 {
		h = n
		goto a
	}
	o = 1
e:
	m.G0 = d + 32
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = -1
b:
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = L - p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = Fn25113(m, N, b, r)
	a = m.M
	t = q + l2
	if s == t {
		goto c
	}
	c = s
	e = b
	i = r
	u = t
f:
	if -1 < c {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O | 32
	if i == 2 {
		k = v
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = l2 - P
d:
	m.G0 = b + 16
	return k
a:
	J = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	o = J
	goto e
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j + U
	k = l2
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto h
	}
	w = 0
i:
	g = e + w
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(f) < uint32(c) {
		goto j
	}
	x = 0
k:
	y = c - x
	*(*int32)(unsafe.Add(a, uint32(g))) = R + y
	if uint32(f) < uint32(c) {
		goto l
	}
	z = 4
m:
	A = e + z
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S - y
	B = u - c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = i - Q
	D = Fn25113(m, T, g, C)
	a = m.M
	if B != D {
		c = D
		e = g
		i = C
		u = B
		goto f
	}
	goto c
h:
	w = 8
	goto i
j:
	x = f
	goto k
l:
	z = 12
	goto m
}
func Fn25594(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f int32
	_ = e
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	d = *(*int32)(unsafe.Add(b, _consts[991]))
	e = Fn25587(m, d, 68767622, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn25595(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f int32
	_ = e
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	d = *(*int32)(unsafe.Add(b, _consts[991]))
	e = Fn25587(m, d, 68805695, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn25598(m *base.Module, l0 int64) {
	a := m.M
	var b, c, d int64
	var e int32
	_ = e
	b = *(*int64)(unsafe.Add(a, _consts[926]))
	if l0 == b {
	} else {
		e = 0
		c = base.I64_div_s(l0, int64(16))
		*(*uint32)(unsafe.Add(a, _consts[992])) = uint32(c)
		*(*int64)(unsafe.Add(a, _consts[926])) = l0
		d = base.I64_div_s(l0, int64(2048))
		*(*int32)(unsafe.Add(a, _consts[993])) = base.I32_wrap_i64(d) + 1
	}
	return
}
func Fn25614(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a, e, f, j, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 1 <= d {
		a = (c + 13) & -2
		e = d
		f = 0
		for {
			j = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
			g = f*31 + j
			h = e + -1
			if h != 0 {
				a = a + 2
				e = h
				f = g
				continue
			}
			break
			break
		}
		i = g
	} else {
		i = 0
	}
	return i
}
func Fn25616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, f, k, g, l, e, c, h, n, o, s, t, d, p int32
	var q, i int32
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l1 < 1 {
		i = j
		goto b
	}
	f = l0
	k = l1
	g = j
e:
	l = b + 8
	e = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if b != 0 {
		goto f
	}
	c = 98526568
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto h
	}
	if h != 0 {
		goto c
	}
	d = 1
a:
	if d == -1 {
		i = g
		goto b
	}
	p = d + g
	q = k + -1
	if q != 0 {
		f = f + 2
		k = q
		g = p
		goto e
	}
	i = p
b:
	m.G0 = b + 16
	return i
f:
	c = b
	goto g
c:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	d = -1
	goto a
h:
	n = e & 64512
	if h != 0 {
		goto i
	}
	if n != 55296 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e<<10 + -56557568
	d = 0
	goto a
d:
	s = Fn25128(m, l, o, 0)
	a = m.M
	d = s
	goto a
i:
	if n != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	o = e + h + -56320
	goto d
}
func Fn25618(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, g, c, h int32
	if l0 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		b = f << 1
		d = Fn84(m, b+18, 4)
		a = m.M
		if d == 0 {
			g = 0
			*(*int32)(unsafe.Add(a, _consts[0])) = 48
			c = g
		} else {
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(b+2)<<5 | 4
			c = d + 16
		}
		if f == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryCopy(m, c, (e+13)&-2, b)
			}
		}
		h = 0
		*(*uint16)(unsafe.Add(a, uint32(c+b))) = uint16(h)
		return c
	}
	return 0
}
func Fn25622(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, i, j int32
	_ = d
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[994]))
	f = *(*int32)(unsafe.Add(a, _consts[506]))
	b = 3
	c = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(e-f)>>(uint(b)%32)) | c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, _consts[995]))
	i = *(*int32)(unsafe.Add(a, _consts[506]))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(uint32(h-i)>>(uint(b)%32)) | c
	j = Fn25623(m, l0)
	a = m.M
	return j
}
func Fn25630(m *base.Module) {
	a := m.M
	var h, b, c, i, j, k, d, e, l, n, o, f, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[506]))
	b = -123904
	for {
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[996])))
		if c == 0 {
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[994]))
			k = *(*int32)(unsafe.Add(a, _consts[506]))
			d = 3
			e = -2147483648
			*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(j-k)>>(uint(d)%32)) | e
			l = *(*int32)(unsafe.Add(a, uint32(c)+8))
			n = *(*int32)(unsafe.Add(a, _consts[995]))
			o = *(*int32)(unsafe.Add(a, _consts[506]))
			*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32(n-o)>>(uint(d)%32)) | e
			f = Fn25623(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32(82575928-h)>>3) | -2147483648
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = f
		}
		g = b + 4
		if g != 0 {
			b = g
			continue
		}
		break
		break
	}
	return
}
func Fn25634(m *base.Module) int64 {
	a := m.M
	var i, d, b, j, c, k, e int32
	var f, g, h, l, n, o int64
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	j = m.G0
	c = j - d
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[997]))
	e = Fn25(m, k, 1, c+8)
	a = m.M
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		f = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		l = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(l)
	} else {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
	}
	m.G0 = c + 16
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	o = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	m.G0 = b + 16
	return o + n*1000000000
}
func Fn25636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var a, b, c, g, h, d, e int32
	a = l0
	b = l1
	c = l2
b:
	if c != 0 {
		goto c
	}
	return 0
a:
	return e
c:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	d = 1
	e = h - g
	if e == 0 {
		a = a + d
		b = b + d
		c = c + -1
		goto b
	}
	goto a
	goto a
}
func Fn25637(m *base.Module, l0 int32, l1 int64, l2 int64) {
	j := m.M
	var b, c, d, e, a, f, g, h, i int64
	b = 4294967295
	c = l2 & b
	d = l1 & b
	e = c * d
	a = 32
	f = int64(uint64(l1) >> (uint(a) % 64))
	g = int64(uint64(e)>>(uint(a)%64)) + c*f
	h = int64(uint64(l2) >> (uint(a) % 64))
	i = g&b + h*d
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = int64(uint64(g)>>(uint(a)%64)) + h*f + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = i<<(uint(a)%64) | e&b
	return
}
func Fn25645(m *base.Module, l0 float64) float32 {
	var a, b float64
	a = base.F64_mul(l0, l0)
	b = base.F64_mul(l0, a)
	return base.F32_demote_f64(base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(2.718311493989822e-06)), float64(-0.00019839334836096632))), base.F64_add(l0, base.F64_mul(b, base.F64_add(base.F64_mul(a, float64(0.008333329385889463)), float64(-0.16666666641626524))))))
}
func Fn25646(m *base.Module, l0 float64) float32 {
	var a, b float64
	a = base.F64_mul(l0, l0)
	b = base.F64_mul(a, a)
	return base.F32_demote_f64(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.499999997251031)), float64(1)), base.F64_mul(b, float64(0.04166662332373906))), base.F64_mul(base.F64_mul(a, b), base.F64_add(base.F64_mul(a, float64(2.439044879627741e-05)), float64(-0.001388676377460993)))))
}
func Fn25659(m *base.Module, l0 float32, l1 float32) float32 {
	var a int32
	var b, c, d float32
	if base.F32_ne(l0, l0) != 0 {
		d = l1
		goto a
	}
	if base.F32_eq(l1, l1) != 0 {
		goto b
	}
	return l0
a:
	return d
b:
	a = base.I32_reinterpret_f32(l0)
	if -1 < base.I32_reinterpret_f32(l1)^a {
		goto c
	}
	if a < 0 {
		goto d
	}
	b = l1
e:
	return b
c:
	if base.F32_lt(l0, l1) != 0 {
		goto f
	}
	c = l1
g:
	d = c
	goto a
d:
	b = l0
	goto e
f:
	c = l0
	goto g
}
func Fn25660(m *base.Module, l0 float32, l1 float32) float32 {
	var a int32
	var b, c, d float32
	if base.F32_ne(l0, l0) != 0 {
		d = l1
		goto a
	}
	if base.F32_eq(l1, l1) != 0 {
		goto b
	}
	return l0
a:
	return d
b:
	a = base.I32_reinterpret_f32(l0)
	if -1 < base.I32_reinterpret_f32(l1)^a {
		goto c
	}
	if a < 0 {
		goto d
	}
	b = l0
e:
	return b
c:
	if base.F32_lt(l0, l1) != 0 {
		goto f
	}
	c = l0
g:
	d = c
	goto a
d:
	b = l1
	goto e
f:
	c = l1
	goto g
}
func Fn25668(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn25669(m, a, l1, l2, l3, l4^int64(-9223372036854775807-1))
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
func Fn25670(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn25669(m, a, l1, l2, l3, l4)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
func Fn25671(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d int64
	var e, f int32
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(b) < uint64(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(uint64(d) < uint64(c))
	}
	return e | f
}
func Fn25673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	c := m.M
	var r, b, f, g, h, i, j, k, l, a, s, t, n, o int32
	var d, p, e, q, u int64
	r = m.G0
	b = r - 16
	m.G0 = b
	f = 82491224
	d = l1 & 9223372036854775807
	p = 9223090561878065152
	if d == p {
		goto b
	}
	g = base.B2i32(uint64(p) < uint64(d))
c:
	if g != 0 {
		a = f
		goto a
	}
	e = l3 & 9223372036854775807
	q = 9223090561878065152
	if e == q {
		goto d
	}
	h = base.B2i32(uint64(e) < uint64(q))
e:
	if h == 0 {
		a = f
		goto a
	}
	if base.B2i32(l2|l0|(e|d) == 0) == 0 {
		goto f
	}
	a = 82491232
a:
	u = *(*int64)(unsafe.Add(c, uint32(a)))
	*(*int64)(unsafe.Add(c, uint32(b+8))) = u
	s = int32(*(*uint8)(unsafe.Add(c, uint32(b)+12)))
	t = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.G0 = b + 16
	n = 1
	if s&n != 0 {
		goto g
	}
	o = n
h:
	return o
b:
	g = base.B2i32(l0 != 0)
	goto c
d:
	h = base.B2i32(l2 == 0)
	goto e
f:
	if l3&l1 < 0 {
		goto i
	}
	if l1 == l3 {
		goto j
	}
	i = base.B2i32(l1 < l3)
k:
	if i == 0 {
		goto l
	}
m:
	a = 82491240
	goto a
l:
	if l0^l2|(l1^l3) == 0 {
		goto n
	}
	l = 82491248
o:
	a = l
	goto a
i:
	if l1 == l3 {
		goto p
	}
	j = base.B2i32(l3 < l1)
q:
	if j != 0 {
		goto m
	}
	if l0^l2|(l1^l3) == 0 {
		goto r
	}
	k = 82491248
s:
	a = k
	goto a
j:
	i = base.B2i32(uint64(l0) < uint64(l2))
	goto k
p:
	j = base.B2i32(uint64(l2) < uint64(l0))
	goto q
r:
	k = 82491232
	goto s
n:
	l = 82491232
	goto o
g:
	o = t
	goto h
}
func Fn25679(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	c := m.M
	var l, a int32
	var d, e, f, g, b, h, i, j, k, n, o int64
	l = m.G0
	a = l - 16
	m.G0 = a
	d = 4294967295
	e = l3 & d
	f = l1 & d
	g = e * f
	b = 32
	h = int64(uint64(l1) >> (uint(b) % 64))
	i = int64(uint64(g)>>(uint(b)%64)) + e*h
	j = int64(uint64(l3) >> (uint(b) % 64))
	k = i&d + j*f
	*(*int64)(unsafe.Add(c, uint32(a)+8)) = int64(uint64(i)>>(uint(b)%64)) + j*h + int64(uint64(k)>>(uint(b)%64))
	*(*int64)(unsafe.Add(c, uint32(a))) = k<<(uint(b)%64) | g&d
	n = *(*int64)(unsafe.Add(c, uint32(a)+8))
	o = *(*int64)(unsafe.Add(c, uint32(a)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = o
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = n + (l4*l1 + l2*l3)
	m.G0 = a + 16
	return
}
func Fn25680(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3 <= 63 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(0-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	} else {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3)) % 64))
		b = 0
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn25681(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3 <= 63 {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-l3))%64)) | l2<<(uint(c)%64)
		}
	} else {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3)) % 64)
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
