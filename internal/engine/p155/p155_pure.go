package p155

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p154"
	"math"
	"unsafe"
)

func Fn20(m *base.Module) int32 {
	a := m.M
	var w, c, x, y, h, i, f, z, b, j, g, A, e, B, k, d int32
	var C, D, E, F, l, n, o, p, q, r int32
	var s, t, u, v int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = Fn22(m, c+8, c+12)
	a = m.M
	if x != 0 {
		Fn36(m, 71)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(c)+8))
		h = y + 1
		if h == 0 {
			Fn36(m, 70)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+12))
			f = Fn84(m, i+16, 4)
			a = m.M
			if f == 0 {
				z = 0
				*(*int32)(unsafe.Add(a, _consts[0])) = 48
				b = z
			} else {
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(i)<<5 | 4
				b = f + 16
			}
			if b == 0 {
				Fn36(m, 70)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				s = base.I64_extend_i32_u(h) * base.I64_extend_i32_u(int32(4))
				if base.I32_wrap_i64(int64(uint64(s)>>32)) != 0 {
					A = 0
					*(*int32)(unsafe.Add(a, _consts[0])) = 48
					d = A
				} else {
					j = base.I32_wrap_i64(s)
					g = Fn83(m, j)
					a = m.M
					if g != 0 {
						e = 0
						for {
							if j == e {
								k = g
								break
							}
							B = 0
							*(*uint8)(unsafe.Add(a, uint32(g+e))) = uint8(B)
							e = e + 1
							continue
							break
						}
					} else {
						k = 0
					}
					d = k
				}
				if d == 0 {
					if b == 0 {
					} else {
						t = *(*int64)(unsafe.Add(a, uint32(b+-8)))
						l = base.I32_wrap_i64(t)
						n = int32(1) << (uint(l) % 32)
						Fn86(m, b-n, int32(int64(n)+int64(base.I32_wrap_i64(int64(uint64(t)>>5)))), l)
						a = m.M
					}
					Fn36(m, 70)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					C = Fn21(m, d, b)
					a = m.M
					if C != 0 {
						if b == 0 {
						} else {
							u = *(*int64)(unsafe.Add(a, uint32(b+-8)))
							o = base.I32_wrap_i64(u)
							p = int32(1) << (uint(o) % 32)
							Fn86(m, b-p, int32(int64(p)+int64(base.I32_wrap_i64(int64(uint64(u)>>5)))), o)
							a = m.M
						}
						if d == 0 {
						} else {
							v = *(*int64)(unsafe.Add(a, uint32(d+-8)))
							q = base.I32_wrap_i64(v)
							r = int32(1) << (uint(q) % 32)
							Fn86(m, d-r, int32(int64(r)+int64(base.I32_wrap_i64(int64(uint64(v)>>5)))), q)
							a = m.M
						}
						Fn36(m, 71)
						a = m.M
						base.Wasm_trap_unreachable()
						for {
						}
					} else {
						D = *(*int32)(unsafe.Add(a, uint32(c)+8))
						E = Fn25597(m, D, d)
						a = m.M
						F = m.ExcPending
						if F != 0 {
							return 0
						}
						m.G0 = c + 16
						return E
					}
				}
			}
		}
	}
}
func Fn134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, d, b, e, f, c, g, n, h, o, p, q, i, j int32
	k = 0
	l = m.G0
	d = 16
	b = l - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c <= d-l2 {
		goto a
	}
	g = int32(int64(l1<<(uint(c)%32)) | int64(f))
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 174405
	Fn135(m, l0, base.I32_extend16_s(g))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	o = int32(uint32(l1) >> (uint(16-h) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	i = l2 + h + -16
	j = p
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = i
	m.G0 = b + 16
	return
a:
	q = int32(int64(f) | int64(l1<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+228)) = uint16(q)
	i = c + l2
	j = e
	goto c
b:
	return
}
func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 174508
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn134(m, l0, base.B2i32(l3 != d), 3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174509
	Fn145(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174510
	Fn135(m, l0, base.I32_extend16_s(l2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174511
	Fn135(m, l0, base.I32_extend16_s(l2^-1))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 174512
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn136(m, l0, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 407197259399169
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94809
	f = Fn220(m, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 32 {
		goto c
	}
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i + -1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = Fn220(m, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 32 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j + 1
	goto f
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k, l, n, o, p int32
	_ = e
	d = l4
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 <= l3 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 55971
	c = Fn22911(m, 82573472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 55973
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
a:
	return
}
func Fn984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_ = c
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 601819407450112
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if f&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 140123
	h = Fn24857(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 140124
	Fn1029(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 140125
	Fn1030(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 140126
	Fn1031(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 140127
	Fn1032(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 16
	return
a:
	return
}
func Fn1152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, e, l, n, f, o int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 141496
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = d | 1
	Fn994(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l1 == 0 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141497
	c = Fn997(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141498
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn997(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 141499
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn24925(m, e, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = c
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn1182(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, i, j, k, l, c, n, o, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 152469
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if i&d != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152470
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152471
	c = Fn22911(m, 82542456)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1183(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152473
	Fn1184(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return c
}
func Fn1193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l, n, o, p int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 653006827683843
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 152042
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	Fn1191(m, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1218(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e, l, n, o int32
	var p float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 147171
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82543736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 147172
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1219(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 147174
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Fn1220(m, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return c
}
func Fn1220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, e, i, j, k, c, l, n, d, f, o int32
	var p, q float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 113170
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113171
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 != 5360 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	d = l1
	f = e
e:
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	q = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = q
	m.G0 = b + 32
	return
d:
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 113171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = c
	f = n
	goto e
a:
	return
}
func Fn1327(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, b, g, h, i, j, k, l, n, o, p, q int32
	_ = d
	d = 0
	e = m.G0
	c = e - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 110664
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	b = Fn22911(m, 82551888)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 110665
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	m.G0 = c + 32
	return b
}
func Fn1416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, k, l, n, o, d, e, f, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l1 == g {
		d = l0
		e = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 0 {
		d = l0
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if l1 != j {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 152036
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn2054(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
	e = o
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 152033
	f = Fn22911(m, 82591976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152034
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 152035
	Fn22925(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn1459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, c, e, h, i, j, k, l, n, o, p int32
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 622452430340099
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 144928
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto a
	}
	Fn1455(m, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	var j, k, l, n float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 113154
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 82545344)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113156
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 113157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(j, k)
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	l = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	n = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(l, n)
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, b, k, l, n, o, e, p, q, r, s, t, u, c, f int32
	var v, g, h, w, d, x, y, z int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l3|l1|l4 < i {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l < l4+l1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n < l4+l3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 756
	o = Fn23114(m, l0)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(o)+32))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = Fn23100(m, e)
	a = m.M
	if q != 0 {
		c = p
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l2-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	c = 4
c:
	f = c + 11
	v = base.I32_rem_u_s(f, c)
	g = c * l4
	if g == 0 {
		goto d
	}
	h = f - v
	base.MemoryCopy(m, l2+h+c*l3, l0+h+c*l1, g)
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 757
	d = Fn22911(m, 82571680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 759
	Fn22925(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn1661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, d, c, e, f, g, k, l, n, o, p, q, r, h int32
	var s int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10947871637505
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 <= e {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2551
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = base.I32_div_s(e*3, int32(2))
	if f < l1 {
		goto d
	}
	g = f
e:
	k = Fn3638(m, c, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l1
	goto e
a:
	return
}
func Fn1720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, d, c, j, e, k, l, n, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn22907(m, 82491784, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	Fn1608(m, l1, e, c, e, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[2]))
		o = *(*int32)(unsafe.Add(a, _consts[3]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1754(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, e, c, i, j, k, f, l, d, n, o, p int32
	var q int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == g {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = Fn25562(m, q)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = k
b:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = b + 32
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 51006
	d = Fn22911(m, 82571424)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51007
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 51008
	Fn22925(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn1814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59434
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn1635(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59435
	c = Fn22911(m, 82572704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59436
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59437
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 == d {
		goto b
	}
	if l2 != 0 {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		i = *(*int32)(unsafe.Add(a, _consts[3]))
		j = base.I32_div_s(l0-i, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7600
	c = Fn22911(m, 82572704)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7602
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn2343(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, d, e, c, k, l, n, f, o, p, q, r, g, h int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto a
	}
	g = d
	h = l0
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33831
	c = Fn22911(m, 82594000)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = f - e
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = -2
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = r
		h = c
		goto b
	}
	return 0
}
func Fn2357(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, i, c, j, k, l, n, o, p, q, r, e, f int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i <= -1 {
		goto a
	}
	e = d
	f = l0
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33829
	c = Fn22911(m, 82594000)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = -8589934591
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = base.I32_div_s(c-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		e = r
		f = c
		goto b
	}
	return 0
}
func Fn2453(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, f, i, j, k, l, n, o, p, d, q, r int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36380
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l0 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 36381
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = Fn1714(m, i, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 36382
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = Fn1714(m, l, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	d = p
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn2884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, d, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h + i<<3
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&-2 == 426 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54629
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		d = 1
		goto a
	}
b:
	d = 0
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = p
		goto a
	}
d:
	return 0
}
func Fn2889(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, l, n, f, c, o, g, p, h, q, r int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54718
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = e | 1
	Fn2873(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54720
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == n {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&3 != 0 {
		h = 0
		goto d
	}
	o = base.I32_rem_s(c, int32(100))
	g = 0
	p = base.I32_rem_s(c, int32(400))
	h = base.B2i32(o != g) | base.B2i32(p == g)
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return h
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2894(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, u, e, v, w, x, d, y, z, f, g, h, i int32
	var j, k, l, n, o, p, q, c, A, B int32
	r = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 234981955731457
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 234977660764160
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	e = Fn2876(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54713
	if e != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54714
	d = Fn2889(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch z {
	case 0:
		goto d
	case 1:
		q = 32
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	default:
	}
	if d != 0 {
		goto o
	}
	p = 335
p:
	q = p
e:
	c = q
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	m.G0 = b + 48
	return c + B + -1
d:
	c = 1
	goto a
n:
	if d != 0 {
		goto q
	}
	o = 305
r:
	c = o
	goto a
m:
	if d != 0 {
		goto s
	}
	n = 274
t:
	c = n
	goto a
l:
	if d != 0 {
		goto u
	}
	l = 244
v:
	c = l
	goto a
k:
	if d != 0 {
		goto w
	}
	k = 213
x:
	c = k
	goto a
j:
	if d != 0 {
		goto y
	}
	j = 182
z:
	c = j
	goto a
i:
	if d != 0 {
		goto A
	}
	i = 152
B:
	c = i
	goto a
h:
	if d != 0 {
		goto C
	}
	h = 121
D:
	c = h
	goto a
g:
	if d != 0 {
		goto E
	}
	g = 91
F:
	c = g
	goto a
f:
	if d != 0 {
		goto G
	}
	f = 60
H:
	c = f
	goto a
G:
	f = 61
	goto H
E:
	g = 92
	goto F
C:
	h = 122
	goto D
A:
	i = 153
	goto B
y:
	j = 183
	goto z
w:
	k = 214
	goto x
u:
	l = 245
	goto v
s:
	n = 275
	goto t
q:
	o = 306
	goto r
o:
	p = 336
	goto p
}
func Fn2901(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != int64(-9223372036854775807-1) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54850
	c = Fn2900(m, l0, 9223372036854775807, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	i = Fn2900(m, c, 1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54853
	k = Fn2900(m, l0, 0-l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto d
	}
a:
	return 0
}
func Fn2927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, g, c, k, l, n, h, o, p, q, r, f, s, t int32
	var u, d, e int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == l1 {
		d = g
		e = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	d = 0
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&-2 != 3960 {
		d = k
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54916
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if p&-2 == 3960 {
		f = l1
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	f = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = Fn2925(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = base.B2i32(s == 0)
		e = u
		goto a
	}
d:
	return 0
}
func Fn2945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, d, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h + i<<3
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&-2 == 426 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 54978
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		d = 1
		goto a
	}
b:
	d = 0
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 54980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(c)+180))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = p
		goto a
	}
d:
	return 0
}
func Fn3068(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o int32
	var p int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56367
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56369
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = Fn2897(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return p
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if !(uint32(j+-3963) < 4294967292) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56369
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56369
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return 0
}
func Fn3081(m *base.Module) {
	a := m.M
	var f, g, b, h, d, i, c, j, e, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 50923
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 82629368)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50924
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn3762(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82629624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 50927
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	n = Fn3759(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = n
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
}
func Fn3095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, g, c, k, l, n, h, o, p, q, r, f, s, t int32
	var u, d, e int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == l1 {
		d = g
		e = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	d = 0
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(o+-3843) < 4294967292 {
		d = k
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 52536
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if 4294967291 < uint32(p+-3843) {
		f = l1
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	f = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 52537
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = Fn2924(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = base.B2i32(s == 0)
		e = u
		goto a
	}
d:
	return 0
}
func Fn3141(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	_ = o
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51578
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82634080)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = base.I32_div_s(c-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = Fn3113(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return l0
	}
a:
	return 0
}
func Fn3429(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, g, c, p, h, d, i, j, k, q, r, e, f int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if p < 1 {
			e = g
			f = c
		} else {
			h = 1
			d = (l0 + 19) & -8
			i = 0
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = 904
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
				l = *(*int64)(unsafe.Add(a, uint32(d)))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = 905
				j = base.I32_wrap_i64(int64(uint64(l)>>32)^l) + h*31
				k = i + 1
				q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if k < q {
					h = j
					d = d + 8
					i = k
					continue
				}
				break
				break
			}
			r = *(*int32)(unsafe.Add(a, uint32(b)+12))
			e = j
			f = r
		}
	} else {
		e = 0
		f = c
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return e
}
func Fn3430(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, g, c, p, h, d, i, j, q, r, k, l, s, t int32
	var e, f int32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		goto b
	}
	e = 0
	f = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < 1 {
		e = g
		f = c
		goto a
	}
	h = 1
	d = (l0 + 15) & -4
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	q = Fn3988(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	k = q + h*31
	l = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l < s {
		h = k
		d = d + 4
		i = l
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = k
	f = t
	goto a
d:
	return 0
}
func Fn3683(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var c, b, h, i, j, e, k int64
	var d, l, n, f, o, g, p, q int32
	c = base.I64_extend_i32_s(l1)
	if l1 < 1970 {
		f = int32(uint32(1972-l1) >> 2)
		e = c*365 + -719050
		o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if l1 <= o {
			k = int64(*(*int32)(unsafe.Add(a, uint32(l0)+68)))
			return e - base.I64_extend_i32_u(f) + k
		}
		g = 2000 - l1
		p = base.I32_div_u_s(g, int32(100))
		q = base.I32_div_u_s(g, int32(400))
		return e + base.I64_extend_i32_u(p) - base.I64_extend_i32_u(f+q)
	}
	b = c*365 + int64(uint64(c+-1969)>>2) + -719050
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d < l1 {
		l = base.I32_div_u_s(l1+-1601, int32(400))
		n = base.I32_div_u_s(l1+-1901, int32(100))
		return base.I64_extend_i32_u(l) - base.I64_extend_i32_u(n) + b
	}
	if l1 == d {
		j = int64(*(*int32)(unsafe.Add(a, uint32(l0)+96)))
		return b + j
	}
	if l1 != d+-1 {
		i = int64(*(*int32)(unsafe.Add(a, uint32(l0)+68)))
		return b + i
	}
	h = int64(*(*int32)(unsafe.Add(a, uint32(l0)+100)))
	return b + h
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, e, l, f, n, g, o, h, p, q int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 812766726193154
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	e = Fn3781(m, d, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		h = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189238
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189239
	f = Fn16257(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189240
	g = Fn16257(m, c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = base.B2i32(g < f) - base.B2i32(f < g)
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3967(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34445637713921
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+132))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8022
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+224))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4202(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j int32
	var k, c float64
	var d, e, f int64
	_ = g
	g = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 64987150155776
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = Fn25517(m)
	a = m.M
	c = base.F64_add(base.F64_mul(k, float64(2.81474976710656e+14)), float64(-1))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		if base.F64_gt(c, float64(0)) != 0 {
			d = 9223372036854775807
		} else {
			d = int64(-9223372036854775807 - 1)
		}
		if base.F64_ne(c, c) != 0 {
			e = 0
		} else {
			e = d
		}
		f = e
	} else {
		f = base.I64_trunc_sat_f64_s(c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f&281474976710655 ^ 25214903917
	m.G0 = b + 16
	return
}
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, c, i, j, k, d, l, n, o, p int32
	_ = f
	e = l3
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81430
	c = Fn22911(m, 82572704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81431
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81432
	Fn22925(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
a:
	return
}
func Fn4308(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, e, l, n, o, p, q, d, r, s, c, g int32
	var t, u, h, v int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		d = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 33801
	e = Fn22911(m, 82682656)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 33802
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	g = -4
	if base.B2i32(uint32(c+-862) < 78)&base.B2i32(c&1016 != 888)&(base.B2i32(uint32(c+-903) < 4294967291)&base.B2i32(uint32(c+-907) < 4294967294))&(base.B2i32(uint32(c+-913) < uint32(g))&base.B2i32(uint32(c+-919) < uint32(g)))&(base.B2i32(uint32(c+-924) < 4294967293)&base.B2i32(uint32(c+-936) < 4294967286)) != 0 {
		h = d
		goto c
	}
	t = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = t
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return h
a:
	return 0
}
func Fn4500(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9531
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82733656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9532
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn5295(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9534
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	Fn3665(m, d, 0, 2048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4503(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 9535
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82733912)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9536
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn5295(m, c, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9538
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	Fn3665(m, d, 0, 2048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, d, j, k, l, n, o, p, q, f, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4641
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	j = Fn3669(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = j ^ e
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+104))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = p ^ e
		goto d
	}
a:
	return 0
}
func Fn4761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, e, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183399398506497
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42703
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn4751(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	e = 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 0
	goto d
a:
	return 0
}
func Fn4764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, e, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183382218637313
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i != n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42699
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn4751(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	e = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 1
	goto d
a:
	return 0
}
func Fn4779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, e, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183493887787009
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42725
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn4751(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		e = 0
		goto d
	}
c:
	e = 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, d, p, q, e, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183476707917825
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+28)))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i == n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42721
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn4751(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		e = 1
		goto d
	}
c:
	e = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn4803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, e, n, o, f, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183360743800833
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	j = Fn4751(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42693
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42695
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	n = Fn3669(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == l {
		f = 1
		goto d
	}
c:
	f = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn4806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, d, l, e, n, o, f, p, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183339268964353
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	j = Fn4751(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42688
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42690
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	n = Fn3669(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == l {
		f = 0
		goto d
	}
c:
	f = 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return f
a:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn5013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l1 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3531
	c = Fn22911(m, 82572704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn1605(m, c, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3533
	Fn22925(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3534
	p = Fn5014(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return p
	}
a:
	return 0
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, d, e, c, n, o, p, q, r, s, f, g, h, t int32
	var i, j, u int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l2 <= l1 {
		i = d
		j = e
		goto b
	}
	c = l1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8964
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != l3 {
		h = n
		goto e
	}
	f = 1
	g = c + f
	if l2 != g {
		c = g
		goto c
	}
	h = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = h
	j = t
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return i
d:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, f, b, g, h, i, j, k, l, n, o int32
	_ = d
	d = 0
	e = m.G0
	c = e - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 3762
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	b = Fn22911(m, 82724104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3763
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	Fn5065(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(b-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l5
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
		n = *(*int32)(unsafe.Add(a, _consts[16]))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
		o = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = c + 32
		return b
	}
a:
	return 0
}
func Fn5114(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, i, j, k, l int32
	_, _ = e, i
	d = l0
	e = 0
	f = m.G0
	b = f - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3803
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82713416)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 39784282062848
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 18266495909888
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	Fn4668(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(d)
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 64
		return c
	}
a:
	return 0
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3863
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82715480)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 64222645977088
	Fn4841(m, c, l1, h, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n, o, p int32
	_ = d
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3871
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82717296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 63999307677696
	Fn4830(m, c, l0, h, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, e, i, c, j, k, l, n, o, p, f, g, q int32
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38933
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l3 == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if l1 != i {
		f = e
		g = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38935
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+116))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = p
	g = n
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37585258807297
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+136))
	d = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 8752
	if l3 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	Fn4958(m, l3, l, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o, p int32
	_, _ = e, n
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 38629
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38631
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = Fn3413(m, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if base.B2i32(uint32(j+-861) < 86) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38631
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 38631
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return
}
func Fn5526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, l, e, n, o, p, c, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 413450731782145
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = Fn1714(m, i, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = l1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96265
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	e = Fn1716(m, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == -1 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96267
	o = Fn1706(m, l1, 0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5552(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, d, l, n, o, p, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96443
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f | 1
	Fn5499(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96445
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto b
	}
	d = Fn5061(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96447
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn5022(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, b, i, e, j, d, c, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = g, r
	f = l2
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96540
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = Fn5567(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96541
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82915544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96544
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	r = Fn3413(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
}
func Fn5568(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, b, i, e, j, d, c, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = g, r
	f = l2
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96545
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = Fn5567(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96546
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 82915544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 96547
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 96549
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	r = Fn3413(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
}
func Fn5853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, c, i, j, k, e, l, n, f, o, p int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137740
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137741
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn5544(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137743
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = Fn5540(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 137744
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = Fn5544(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = base.B2i32(e == l)
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, e, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 5500
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82767600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5501
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if j&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5502
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn5498(m, c, l2, d, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5503
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn5496(m, c, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, e, l, f, g, n, h, o, p int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 416581762940930
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn12420(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96994
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn12420(m, f, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 96995
	h = Fn22911(m, 82772064)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return h
	}
a:
	return 0
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106056
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106057
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-5259) < 2 {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
a:
	return
}
func Fn6069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162628
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-5065) {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
a:
	return
}
func Fn6193(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, f, d, j, c, k, l, n, o, p, q, r, g, h int32
	var s int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 455361022656513
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
		g = e
		h = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 106023
	c = Fn6054(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 106025
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+132))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = p
	h = r
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, l, n, o, p, e, f, q int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 106047
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == 0 {
		e = l2
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106048
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 106049
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, c, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = n
	f = p
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return e
a:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn6221(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, f, g, j, k, d, l, c, n, o, p, q int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == e {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162692
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	j = Fn12477(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162693
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162694
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = Fn6219(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
c:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6243(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 678317069959169
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157934
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, i+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-5029) {
		e = d
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6298(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 678523228389377
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157982
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, i+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157983
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-5029) {
		e = d
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 72049
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72051
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = Fn6074(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if j&-2 == 1454 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72051
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 72051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return 0
}
func Fn6610(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, e, k, d, l, n, o, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126275
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if i&1 != 0 {
		goto b
	}
	Fn17532(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126277
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	d = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, e, d, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126333
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn13684(m, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126335
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+120))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = l
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 float64) float64 {
	a := m.M
	var h, i, b, j, d, c, k, l, n int32
	var o, p, f, e, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 900697591644161
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == h {
		goto a
	}
	c = Fn13616(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209711
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	o = *(*float64)(unsafe.Add(a, uint32(c)+16))
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 32
	f = base.F64_div(l2, o)
	e = base.F64_add(f, f)
	if base.F64_le(e, float64(1)) != 0 {
		goto c
	}
	g = base.F64_sub(float64(2), e)
d:
	return base.F64_add(p, base.F64_mul(g, float64(12)))
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
c:
	g = e
	goto d
}
func Fn6917(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 874906313031681
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203706
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, i+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-3847) < 2 {
		e = d
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 831561503080449
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3618(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 193615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-4653) < 2 {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = Fn6925(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6931(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 814016561676289
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	h = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 193611
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if d == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn6919(m, c, i+-1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 48
	return j
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn6994(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, d, i, j, k, c, l, e, n, o int32
	var p float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 203081
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203082
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+228))
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 203083
	if c != e {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		p = *(*float64)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		return p
	}
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn7076(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, d, n, o, p, f, q, r, s int32
	var c, t, e, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 541857369030657
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	c = float64(25)
	t = *(*float64)(unsafe.Add(a, uint32(f)+16))
	e = base.F64_add(t, float64(20))
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto a
	}
	i = e
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return float64(0)
d:
	i = h
	goto e
a:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	g = e
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 205012
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205013
		c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(l0-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 205212
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205213
		c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(l0-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7229(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, d, q, r int32
	var s, t, u int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201127
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn25510(m, 82796584)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn22907(m, h, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = Fn3469(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
}
func Fn7230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, b, g, h, c, i, d, j, k, l, n, o, p, q, r int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 863846772244481
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto a
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = Fn7231(m, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201131
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = base.I32_div_s(l0-p, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l5
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = r
		m.G0 = b + 32
		return
	}
b:
	return
}
func Fn7253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n int32
	var o, p float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 864774485180417
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn6611(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201347
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = Fn7258(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 201348
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 201349
	j = Fn12063(m, base.F64_add(o, base.F64_mul(p, float64(-0.5))))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7323(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, e, c, j, k, l, d, n, o, f, p int32
	var q, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c != 0 {
		goto b
	}
	f = e
	g = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
d:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+152))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
	g = q
	goto c
a:
	return float64(0)
}
func Fn7324(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, e, c, j, k, l, d, n, o, f, p int32
	var q, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	f = e
	g = float64(0)
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
d:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202799
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+228))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 202800
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
	g = q
	goto c
a:
	return float64(0)
}
func Fn7554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o, p, q int32
	var r, s float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 882787578019841
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	d = Fn6611(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 205541
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 205543
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+128))
	s = m.T0[k].(func(*base.Module, int32, int32) float64)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn12062(m, base.F64_add(r, s))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 210992
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 210993
		c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(l0-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 211175
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211176
		c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(l0-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = base.I32_div_s(l0-r, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = t
		m.G0 = b + 32
		return
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7809(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, k, d, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191373
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	j = Fn1708(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 191374
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 191375
	n = Fn7810(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n+2 < l {
		e = 1
		goto d
	}
b:
	e = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, f, l, n, o, p int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 124087
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 82843552)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124088
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 124089
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn7818(m, c, e, l+l1, n+l2, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return c
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, f, g, c, d, e, n, o, h, i, p, j, q int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if l2 < g {
		j = f
		goto b
	}
	c = 0
c:
	if l1 < 1 {
		goto d
	}
	d = 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 124122
	e = Fn7812(m, l0, d, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 124124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto f
	}
	Fn7814(m, e, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = d + 1
	if l1 != h {
		d = h
		goto e
	}
d:
	i = c + 1
	if i != l2 {
		c = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = p
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return
f:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192887
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn7812(m, l1, h, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 192890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+100))
	m.T0[l].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn7937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, i, d, j, e, k, g, l, n, o, p, q, c, r int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == f {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j <= l1 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121509
	e = Fn3618(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = 0
	if e == g {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-2169) < 14 {
		c = e
		goto a
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
b:
	return 0
}
func Fn8131(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var t, u, b, h, g, v, i, w int32
	var j, x, k, l, c, d, e, n, o, f, p, q, r, s float64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 712414815322113
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == t {
		goto e
	}
	j = float64(0)
	x = *(*float64)(unsafe.Add(a, uint32(g)+24))
	k = *(*float64)(unsafe.Add(a, uint32(g)+16))
	l = base.F64_sub(x, k)
	if base.F64_le(l, j) != 0 {
		i = h
		s = j
		goto f
	}
	c = float64(0)
	d = float64(1)
	e = base.F64_div(base.F64_sub(l1, k), l)
	if base.F64_ne(d, d) != 0 {
		o = d
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	f = e
g:
	if base.F64_ne(c, c) != 0 {
		q = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto b
	}
	r = f
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = v
	s = base.F64_mul(r, float64(140))
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	m.G0 = b + 32
	return s
e:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = o
	goto g
a:
	if base.F64_le(d, e) != 0 {
		goto j
	}
	n = e
k:
	o = n
	goto c
j:
	n = d
	goto k
d:
	r = q
	goto h
b:
	if base.F64_ge(c, f) != 0 {
		goto l
	}
	p = f
m:
	q = p
	goto d
l:
	p = c
	goto m
i:
	return float64(0)
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 589114894188545
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l3 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137165
	h = Fn1709(m, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 1 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137167
	j = Fn1702(m, l3, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn8261(m, l0, l1+c, l2, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	d = c + 1
	n = Fn1709(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d < n {
		c = d
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65199
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = d | 1
	Fn8354(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65200
	e = Fn8355(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn9042(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[2]))
		o = *(*int32)(unsafe.Add(a, _consts[3]))
		p = base.I32_div_s(l0-o, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, d, l, n, o, p, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 65316
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = f | 1
	Fn8354(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65318
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto b
	}
	d = Fn5061(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 65320
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn5022(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82135
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-777) < 26 {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
a:
	return
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 73724
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l2 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73725
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	d = Fn21022(m, l2, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 73726
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+100))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return o
	}
a:
	return 0
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4773
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 82752720)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4774
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn5645(m, c, e, k, j, l2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4775
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn10548(m, l1, c, 0, l3, l4)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, b, i, c, j, e, k, l, n, o, p, d, q, r int32
	var s, t, u int32
	_ = g
	f = l1
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44965
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = Fn4163(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-2219) < 12 {
		d = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return
a:
	return
}
func Fn9097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, e, j, c, k, f, l, n, g, o, p, d, q, r int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 67962
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 67963
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = 0
	if c == f {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if base.B2i32(uint32(g+-4441) < 134)&base.B2i32(uint32(g+-4573) < 4294967182) != 0 {
		d = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = base.I32_div_s(l0-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = u
	m.G0 = b + 32
	return
a:
	return
}
func Fn9423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110154
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-4977) < 2 {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
a:
	return
}
func Fn9486(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, d, e, c, j, f, k, l, n, o, p, q int32
	var r float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 732236089393154
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == g {
		goto b
	}
	c = Fn17681(m, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 170489
	if c == f {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+132))
	r = m.T0[n].(func(*base.Module, int32) float64)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, c, h, b, i, d, j, k, e, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 110211
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	b = Fn22911(m, 82914952)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	e = 2048
	l = base.I32_div_s(b-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(b-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = c + 32
	return b
}
func Fn9616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91774
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91776
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = Fn1709(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if base.B2i32(uint32(j+-1) < 2) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91776
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91776
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return 0
}
func Fn9645(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, e, f, g, n, o, p int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464767001034757
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn22911(m, 82921800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108213
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = Fn9632(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108214
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9643(m, c, f, e, d, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9646(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, e, f, g, n, o, p int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464779885936645
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn22911(m, 82921800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108216
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = Fn9631(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108217
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9643(m, c, f, e, d, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9647(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, e, f, g, n, o, p int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464792770838533
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn22911(m, 82921800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108219
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = Fn9630(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108220
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9643(m, c, f, e, d, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9653(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, d, e, f, g, n, o, p int32
	var h int64
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 464848605413381
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = Fn22911(m, 82921800)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108232
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	g = Fn9629(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 108233
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9643(m, c, f, e, d, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn9707(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135147
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, d, n, c, o, p int32
	_, _ = e, h
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135151
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn4163(m, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135152
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+132))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 82940096)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn9713(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135157
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9719(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135178
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135179
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9733(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135218
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135219
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9737(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135225
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9751(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135243
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135244
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9770(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135341
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135342
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9784(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135365
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9795(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135376
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9809(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135408
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9813(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135415
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9833(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135455
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9837(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135462
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9891(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135607
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9903(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135613
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135614
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9909(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135620
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135621
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn9922(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 135628
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn25510(m, 83299800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn22907(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 135629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&1 != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4))) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn10085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	var n, o float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173652
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn10082(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173653
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173654
	o = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173655
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13485(m, d, base.F64_add(n, float64(5)), o)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return d
}
func Fn10100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l int32
	var n, o float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 173577
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn10097(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173578
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173579
	o = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83101624)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn13485(m, d, base.F64_add(n, float64(10)), o)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return d
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, f, c, n, g, o, p, d, q, r int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 70074
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if k&e != 0 {
		goto c
	}
	Fn10151(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70075
	if l1 == 0 {
		goto d
	}
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c == f {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n != l2 {
		d = 1
		goto b
	}
	g = 0
	if l3 == g {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 70077
	o = Fn5813(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = base.B2i32(o != l3)
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, d, l, n, o, p, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64586
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = f | 1
	Fn10179(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64588
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto b
	}
	d = Fn5061(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 64590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn5022(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, e, j, k, l, f, d, n, o, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 560218354221058
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == g {
		goto b
	}
	j = Fn5560(m, c, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130438
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == l {
		goto b
	}
	n = Fn5560(m, d, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return base.B2i32(j|n != p)
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn10282(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var e, d, f, b, g, h, i, j, c, k, l, n, o int32
	e = l3
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	if base.F64_le(l2, float64(0)) == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 178295
	c = Fn22911(m, 82573472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178297
	Fn22925(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
a:
	return
}
func Fn10378(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	var p float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163390
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn10379(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163392
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163393
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return base.F64_add(p, float64(10))
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10380(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o int32
	var p float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 163394
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn10379(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+152))
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 163397
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return base.F64_add(p, float64(20))
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l2 == d {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169169
	j = Fn1709(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169170
	c = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169172
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
a:
	return
}
func Fn10602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, d, l, n, o, p int32
	_ = n
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47520
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82969056)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47521
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn10599(m, c, l0, e, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47523
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	n = Fn3413(m, d, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
}
func Fn10626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, l, d, n, e, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45367
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45369
	d = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		e = d
		goto a
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn10602(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45371
	e = c
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45373
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = l
	goto e
b:
	return
}
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91922
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91923
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+132))
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91924
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91925
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = Fn10881(m, l2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return k
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn11178(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, d, e, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 163866
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if i&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163867
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163869
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto b
	}
	l = Fn18001(m, d, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, j, k, c, e, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == f {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 154697
	d = Fn13422(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = Fn13396(m, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 154700
	l = Fn13358(m, c, l3, l3, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn11264(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, i, c, j, k, d, l, e, n, o int32
	var p, q float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157323
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&c != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157324
	d = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = Fn11222(m, l0, l1, d, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157325
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn11222(m, l0, l1, e, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return base.F64_add(base.F64_add(p, q), float64(5))
	}
a:
	return float64(0)
}
func Fn11275(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, i, c, j, k, d, l, e, n, o int32
	var p, q float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 157435
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	j = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if j&c != 0 {
		goto b
	}
	Fn18259(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157436
	d = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = Fn11222(m, l0, l1, d, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157437
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = Fn11222(m, l0, l1, e, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return base.F64_add(base.F64_add(p, q), float64(5))
	}
a:
	return float64(0)
}
func Fn11733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186565
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83027040)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186566
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82645600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3913(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = base.I32_div_s(c-n, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn11879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o, p int32
	_ = h
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44481
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	h = Fn3413(m, c, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return l0
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44477
	d = Fn22911(m, 82572704)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn1605(m, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44479
	Fn22925(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12138(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	Fn25600(m, 83044368, 18)
	a = m.M
	return
}
func Fn12476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, d, k, l, n, o, e, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41069
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn12477(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41070
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41072
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	k = Fn3499(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41073
	n = Fn12477(m, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto d
	}
a:
	return 0
}
func Fn12482(m *base.Module) int32 {
	a := m.M
	var g, h, b, i, e, j, c, k, d, f, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 41099
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = e | 1
	Fn12459(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41100
	c = Fn22911(m, 83060024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 41101
	f = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn12480(m, c, 1, d, d, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn12484(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, e, f, l, n int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41105
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = d | 1
	Fn12459(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41106
	c = Fn22911(m, 83060024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41107
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn12461(m, c, 1, l0, e, e, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn12519(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 762610098110465
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177560
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, i+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177561
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-7067) {
		e = d
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 191653
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191654
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 191655
	e = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn13485(m, d, base.F64_mul(e, base.F64_convert_i32_s(k)), base.F64_mul(e, base.F64_convert_i32_s(l)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return d
}
func Fn12844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, e, i, c, j, k, d, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186803
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = e | 1
	Fn12845(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186804
	c = Fn22911(m, 83061784)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186805
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn12729(m, c, l0, l1, k, d, d, 1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn12871(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, k, c, d, l, n, o, p, q int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 159280
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[83]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f | 1
	Fn12869(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159282
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == k {
		goto b
	}
	d = Fn5061(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 159284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn5022(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12934(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, e, c, k, f, l, g, n, o, p, q, r, h, i int32
	var s int32
	_ = o
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 704748298698754
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == d {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		h = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164088
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	g = Fn12844(m, l, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 164089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	o = Fn3413(m, c, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = r
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 374602752589825
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12951(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87220
	l = Fn13488(m, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn12976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q int32
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 374615637491713
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == c {
		goto b
	}
	Fn12952(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87223
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		j = *(*int32)(unsafe.Add(a, _consts[3]))
		k = base.I32_div_s(l0-j, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
		l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		o = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		p = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = o
		m.G0 = b + 32
		return
	}
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn12982(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87361
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn12956(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87362
	c = Fn12956(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = Fn12116(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87366
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	Fn13489(m, d, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn12985(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var g, h, b, i, j, k, l, n int32
	var c, o, d, e, f, p float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87370
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = float64(-1)
	Fn12982(m, l0, base.F64_add(l1, c), base.F64_add(l2, c))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87371
	if l3 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 87373
	o = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	d = float64(-1)
	e = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	f = base.F64_add(e, e)
	p = *(*float64)(unsafe.Add(a, uint32(l3)+24))
	Fn12982(m, l0, base.F64_add(base.F64_add(base.F64_add(l1, o), d), f), base.F64_add(f, base.F64_add(base.F64_add(l2, p), d)))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return
}
func Fn13111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	i = base.I32_div_s(l0-h, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(g+i))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81298
	c = Fn22911(m, 82678352)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81299
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25214754655
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
}
func Fn13199(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	var n float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103668
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83090456)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103669
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103670
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn12950(m, c, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103672
	if c == 0 {
		goto b
	}
	Fn12976(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		n = *(*float64)(unsafe.Add(a, uint32(l0)+72))
		*(*float64)(unsafe.Add(a, uint32(c)+72)) = n
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13400(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	if l0 == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if l0 == d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	if l0 == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	if l0 == f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if l0 == g {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	if l0 == h {
		goto g
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	if l0 != j {
		b = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	return k
a:
	return b
b:
	r = *(*int32)(unsafe.Add(a, _consts[87]))
	b = r
	goto a
c:
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	return q
d:
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	return p
e:
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	return o
f:
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	return n
g:
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	return l
}
func Fn13424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, e, k, l, n int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27453
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = d | 1
	Fn13397(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27454
	c = Fn22911(m, 83099528)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn13398(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27456
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn13393(m, c, l0, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn13449(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, e, n, o, p, q int32
	var r float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 771346061590529
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto b
	}
	c = Fn4076(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179595
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+224))
	e = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	r = Fn13450(m, b, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn13642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92907
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92908
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, c, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92910
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Fn3622(m, c, 0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92911
	l = Fn13629(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
}
func Fn13643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p int32
	_ = k
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92912
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92913
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3617(m, c, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92915
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = Fn3413(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92916
	n = Fn13629(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
}
func Fn13745(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var g, h, b, d, c, i, j, k, l, n, o, e, f int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto a
	}
	e = d
	f = l0
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return f
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17047
	c = Fn22911(m, 83113960)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*float64)(unsafe.Add(a, uint32(c)+40)) = l1
		*(*float64)(unsafe.Add(a, uint32(c)+32)) = l2
		*(*float64)(unsafe.Add(a, uint32(c)+24)) = l1
		*(*float64)(unsafe.Add(a, uint32(c)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = o
		f = c
		goto b
	}
	return 0
}
func Fn13929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186914
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186915
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186916
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13485(m, d, base.F64_mul(e, base.F64_convert_i32_s(k)), base.F64_mul(e, base.F64_convert_i32_s(l)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return d
}
func Fn13972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186927
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186928
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186929
	e = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	Fn13485(m, d, base.F64_mul(e, base.F64_convert_i32_s(k)), base.F64_mul(e, base.F64_convert_i32_s(l)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return d
}
func Fn14101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 143135
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 143136
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(l0-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l7
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l6
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l5
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn14143(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 420253959979009
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97849
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, i+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 97850
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if n&-2 == 1896 {
		e = d
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, c, p, q, r int32
	var s int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 440315752218624
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = Fn22911(m, 83131520)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 102520
	n = Fn22911(m, 83131520)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn14171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, e, i, c, j, k, l, n, f int32
	var o, p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 752568464572417
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == i {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 175222
	c = Fn22911(m, 82573472)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 175224
	Fn22925(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	o = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	m.G0 = b + 32
	if base.F64_gt(p, o) != 0 {
		goto d
	}
	f = l0
e:
	return f
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	f = l1
	goto e
}
func Fn14256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, d, c, k, l, n, o, p, g, q, h, r, e int32
	var s, t int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 213446989709313
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn4067(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 49698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-3817) < 2 {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		e = l
		goto b
	}
	h = g
d:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = r
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14282(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l int32
	var n, o float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 101309
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = e | 1
	Fn14275(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101310
	c = Fn22911(m, 83102656)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 101312
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_mul(l1, o)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(l1, base.F64_neg(n))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
}
func Fn14409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 518084725047297
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn4067(m, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120628
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-1) < 2 {
		e = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	p = Fn14250(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14447(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, g, i, d, c, j, k, l, n, o, p, e, q, r int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 474155799543809
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn3618(m, d, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110399
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-5573) {
		e = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14527(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 48755
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48757
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	e = Fn4308(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 48759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn3712(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
}
func Fn14557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n int64
	_, _ = d, i
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 40467
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	c = Fn22911(m, 83152000)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40468
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40469
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 32
	n = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 175548198289408
	Fn1605(m, c, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 48
	return c
}
func Fn14690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l, n int32
	d = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 522792009203712
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 522809189072897
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121723
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn14653(m, l0, l1, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121724
	if l1 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if j != 0 {
		goto b
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(k)
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 48
	return
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn14726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 562498981855233
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l3 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130968
	h = Fn1709(m, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 1 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130970
	j = Fn1702(m, l3, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14719(m, l0, l1+c, l2, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	d = c + 1
	n = Fn1709(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d < n {
		c = d
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn14826(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135849
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82646704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135851
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	e = Fn4073(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135852
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3617(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135853
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n = Fn3712(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
}
func Fn14876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, f, j, c, k, d, l, n, o, g, h, p int32
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == e {
		g = f
		h = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161984
	j = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 695711687507969
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if c == j {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161986
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == k {
		goto a
	}
	l = Fn12281(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = o
	h = l
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 48
	return h
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn14902(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, i, b, j, d, k, c, l, n, o int32
	var e, f, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162110
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn14883(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162111
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn14884(m, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	e = *(*float64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = b + 32
	f = float64(4)
	if base.F64_ne(e, float64(0)) != 0 {
		goto c
	}
	g = float64(10)
d:
	return g
c:
	g = base.F64_add(base.F64_add(e, f), f)
	goto d
}
func Fn15171(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, d, i, j, k, l, f, n, o, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 666475845124098
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155177
	j = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if j&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155179
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == l {
		goto b
	}
	n = Fn17680(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, d, e, l, n, o, p, q, r int32
	var s int32
	_ = h
	f = l2
	g = l3
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 158228
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 83179352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 158229
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < d {
		e = l1
	} else {
		e = d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return c
}
func Fn15223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, d, j, k, l, n, c, o, p, q, e, f, g, r int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188436
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188437
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-6525) < 4294967294 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n
	f = l1
	g = d
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	m.G0 = b + 32
	return
d:
	c = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188437
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = p
	f = c
	g = q
	goto e
a:
	return
}
func Fn15280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 126729
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126731
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = Fn2187(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if base.B2i32(uint32(j+-1) < 2) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126731
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 126731
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return 0
}
func Fn15367(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27651
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[103]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = d | 1
	Fn15366(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27652
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27653
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+112))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n & 255
}
func Fn15427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o, p, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 126827
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82755664)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126828
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83193192)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 126829
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		r = base.I32_div_s(l0-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = s
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn15636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, d, g, c, h, i, j, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 350001179918337
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81492
	if d < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(h <= d) {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = *(*int32)(unsafe.Add(a, _consts[3]))
		l = base.I32_div_s(c-k, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l1
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = n
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn15689(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, e, j, d, c, k, f, l, n, o, p, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99722
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	e = Fn15722(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99723
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn22911(m, 82955784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99724
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4624633867356078080
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99726
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	Fn3599(m, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return
}
func Fn15761(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, o, p, e, q, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 555781653004289
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3618(m, d, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 129404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-6211) {
		e = c
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + 1
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn16055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, e, k, l, n, d, c, o, p, q, f, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 122902
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	k = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if k&e != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 122904
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto b
	}
	c = Fn18232(m, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l1 == 0 {
		f = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 122906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	p = Fn18001(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return f
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16128(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, d, i, j, k, c, l, n, e, f, o int32
	var p float64
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 188844
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188845
c:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-7583) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = l1
	f = d
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	p = *(*float64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = b + 32
	return p
d:
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 188845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c
	f = n
	goto e
a:
	return float64(0)
}
func Fn16178(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n int32
	var o float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189086
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189087
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return o
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if base.B2i32(j&-2 == 750) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189087
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189087
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return float64(0)
}
func Fn16181(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n int32
	var o float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189088
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189089
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return o
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if base.B2i32(j&-2 == 750) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189089
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189089
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return float64(0)
}
func Fn16191(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, f, b, g, h, i, j, k, l, c, e, n, o, p int32
	var q int64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189127
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l1 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if 4294967293 < uint32(j+-7605) {
		c = l1
		goto b
	}
	k = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189129
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	q = Fn16157(m, e, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return q
}
func Fn16214(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, d, c, h, e, i int32
	var j float64
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 788869528158208
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 788843758354433
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	if c == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183674
	if l1 == 0 {
		goto a
	}
	e = 8
c:
	j = *(*float64)(unsafe.Add(a, uint32(l1+e)))
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	m.G0 = b + 48
	return j
a:
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 183675
	if l1 == 0 {
		goto a
	}
	e = 16
	goto c
d:
	return float64(0)
}
func Fn16248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, d, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184416
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184418
d:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = Fn16240(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
c:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if !(uint32(j+-7243) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184418
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		d = l1
		goto b
	}
	c = Fn25607(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		d = c
		goto b
	}
	goto d
a:
	return 0
}
func Fn16257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, k, c, l, n, e, f, o, p int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184425
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184426
c:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-7243) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = l1
	f = d
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.G0 = b + 32
	return o
d:
	c = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c
	f = n
	goto e
a:
	return 0
}
func Fn16280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n int32
	var d, e, f, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 178822
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = Fn22911(m, 83104688)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178824
	if l1 == 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 178825
	f = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, c, p, q int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 179304
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 179305
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+188))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto d
	}
	c = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	c = base.B2i32(base.B2i32(o&-2 == 7120) == 0)
	goto b
}
func Fn16563(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, p, d, q, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 132797
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132798
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = *(*int32)(unsafe.Add(a, _consts[105]))
	i = Fn1736(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132799
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	l = Fn1736(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	c = 89443044
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	d = o
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	d = p
	goto f
a:
	return 0
d:
	c = 89443036
	goto e
}
func Fn16805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59454
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	c = Fn15667(m, l2, h, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	k = Fn1736(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	if k != 0 {
		goto c
	}
	d = 40696
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	d = 40692
	goto d
}
func Fn16927(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, d, l, n, f, o, p, q, r int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 637841298161666
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+172))
	d = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148511
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == n {
		goto b
	}
	o = Fn17631(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn16953(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 642153445326850
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn16957(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149515
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149516
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16963(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, d, n, o, p int32
	var q, r, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149565
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn16965(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149566
	c = Fn16968(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149568
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = Fn15477(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = q
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149570
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = Fn16972(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = r
		goto d
	}
a:
	return float64(0)
}
func Fn16964(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, d, n, o, p int32
	var q, r, e float64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 149571
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn16966(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149572
	c = Fn16967(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149574
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = Fn15477(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = q
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149576
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	r = Fn16973(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = r
		goto d
	}
a:
	return float64(0)
}
func Fn16991(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, d, e, c, k, l, n, f, o, p, q, r, s, t int32
	var g, h, u int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136481
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn16993(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136483
	if c == 0 {
		goto c
	}
	n = base.I32_div_s(k, int32(2))
	f = Fn15501(m, c, base.F64_convert_i32_s(n))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = t
	h = f
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, d, e, c, k, f, l, n, o, p, q, r, g, h int32
	var s int32
	var t float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e != 0 {
		g = d
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136462
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	t = Fn16978(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136464
	if c == 0 {
		goto c
	}
	f = Fn15501(m, c, t)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = r
	h = f
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17102(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 638270794891266
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17100(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148611
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148612
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17108(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 638610097307650
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17100(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148690
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148691
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17183(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650447027175426
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17184(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151446
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151447
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17189(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, c, j, k, l, n, o int32
	var p float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650464207044610
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn17186(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151449
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = Fn17187(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	l = Fn15501(m, c, base.F64_mul(p, float64(-0.5)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
}
func Fn17191(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, c, j, k, l, n, o int32
	var p float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650481386913794
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn17186(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151453
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = Fn17187(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	l = Fn15501(m, c, base.F64_mul(p, float64(0.5)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
}
func Fn17196(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 645168512368642
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17197(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150217
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 150218
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17216(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 649536494108674
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17217(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151234
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151235
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17238(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n, o, p, q, r int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 151047
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(g+h<<3)+116))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 151050
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+112))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17329(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, i, c, j, k, l, n, o, p, q, f, g int32
	var r float64
	_ = l
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == d {
		f = e
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136315
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	r = Fn15477(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 136316
	c = Fn22911(m, 82569200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136317
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136318
	l = Fn1982(m, c, r)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 136319
	o = Fn1573(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = q
	g = o
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = f
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn17378(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f, b, g, h, c, i, d, j, k, l, n, o, p int32
	var q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643008143818754
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn17271(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149714
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	q = m.T0[n].(func(*base.Module, int32, int32) float64)(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return base.F64_mul(q, float64(0.5))
}
func Fn17379(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 643441935515650
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17271(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149815
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149816
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17452(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, j, c, k, e, d, l, f, n, o int32
	var p float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 650112019726338
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = Fn17453(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151368
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	d = Fn16958(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151369
	if d == f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return p
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17492(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, d, e, c, j, f, k, l, n, o, p, q, r int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 670830941962242
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if d == g {
		goto b
	}
	c = Fn17681(m, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156192
	if c == f {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return base.F64_convert_i32_s(o)
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn17704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, d, l, n, o, c, g, h, p, q, r, f int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 187990718545921
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == i {
		goto c
	}
	d = Fn3383(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	g = -2
	if base.B2i32(uint32(c+-5901) < 878)&base.B2i32(uint32(c+-5905) < uint32(g))&(base.B2i32(uint32(c+-5911) < uint32(g))&base.B2i32(uint32(c+-6141) < 4294967068))&base.B2i32(uint32(c+-6347) < 4294967092)&(base.B2i32(uint32(c+-6353) < 4294967292)&base.B2i32(uint32(c+-6777) < 4294966874)) != 0 {
		f = d
		goto b
	}
	h = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		f = h
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43772
	q = Fn13938(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17714(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, j, k, l, n, c, d, o, p, q int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 43890
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	e = Fn17676(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43891
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	l = Fn17676(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43892
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83042416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 43893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn12092(m, d, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = q
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn17735(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, k, l, n, o, p, q, d, r, s int32
	var e, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 43980
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	c = Fn17676(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	l = Fn1736(m, k, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 43982
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	p = Fn1736(m, o, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	d = 89443448
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return e
a:
	return 0
b:
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	e = s
	goto e
c:
	d = 89443456
	goto d
}
func Fn17834(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, d, n, o, p, f, q, r, s, t int32
	var c, e, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799280528883713
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == j {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186098
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186099
	e = Fn17503(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	i = e
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return i
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
d:
	i = h
	goto e
b:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	g = e
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn17836(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o int32
	var p, q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 799263349014529
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186094
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186095
	q = Fn17505(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return base.F64_add(p, q)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn17869(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, b, l, d, n, o, p, f, q, r, s, t int32
	var c, e, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 800156702212097
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == j {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	c = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186303
	e = Fn17503(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	i = e
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return i
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
d:
	i = h
	goto e
b:
	if base.F64_ge(c, e) != 0 {
		goto f
	}
	g = e
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn17871(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o int32
	var p, q float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 800139522342913
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+152))
	d = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186298
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186299
	q = Fn17505(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return base.F64_add(p, q)
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn17957(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, e, o, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 200106821287937
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn17681(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+144))
	e = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = Fn17958(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
}
func Fn17962(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, h, c, i, j, k int32
	var l, n, o, p, d float64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 186051
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	l = Fn17505(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 186052
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = *(*float64)(unsafe.Add(a, uint32(c)+24))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	m.G0 = b + 32
	if k != 0 {
		goto c
	}
	d = float64(0)
d:
	return base.F64_add(base.F64_add(base.F64_add(p, base.F64_add(o, base.F64_add(l, n))), float64(1)), d)
c:
	d = float64(4)
	goto d
}
func Fn17989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	var k float64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156096
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = Fn17505(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156097
	c = Fn22911(m, 83102656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156098
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 156099
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_add(k, float64(4))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	m.G0 = b + 32
	return c
}
func Fn18004(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, e, o, p, q, r int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 200132591091713
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn17681(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46599
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+144))
	e = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = Fn17958(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return p
}
func Fn18021(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, f, j, c, k, l, n, g, o, d, p, q int32
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 96932
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96933
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = Fn5544(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	c = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn5548(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[121]))
	if k != n {
		goto f
	}
	d = c
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return d
d:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	d = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 96935
	g = Fn5544(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto e
	}
	goto c
	goto c
}
func Fn18099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 82837
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l2 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82838
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	c = Fn15667(m, l2, h, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 82840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	k = Fn1736(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	if k != 0 {
		goto c
	}
	d = 47332
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	d = 47328
	goto d
}
func Fn18556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, d, q int32
	var e float64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88285
	c = Fn22911(m, 83101624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88286
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = float64(0)
	Fn13485(m, c, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = c
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88287
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+152))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = o
		goto c
	}
a:
	return 0
}
func Fn18682(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var p, q, b, r, g, s, t, e, u, v, f, w, x int32
	var y, z, A, h, i, B, C, D, E, c, F, j, k, G, H, I float64
	var J, d, l float64
	var n, o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189998
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	g = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189999
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = m.G0
	e = t - 16
	m.G0 = e
	n = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			c = base.F64_sub(l1, l1)
		} else {
			u = Fn25643(m, l1, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch u & 3 {
			default:
				B = Fn25647(m, i, h, 1)
				a = m.M
				c = B
			case 1:
				C = Fn25648(m, i, h)
				a = m.M
				c = C
			case 2:
				D = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(D)
			case 3:
				E = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(E)
			}
		}
	} else {
		if uint64(n) < 1045430272 {
			c = l1
		} else {
			A = Fn25647(m, l1, float64(0), 0)
			a = m.M
			c = A
		}
	}
	m.G0 = e + 16
	v = m.G0
	f = v - 16
	m.G0 = f
	o = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		if 2146435071 < uint64(o) {
			d = base.F64_sub(l1, l1)
		} else {
			w = Fn25643(m, l1, f)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(f)+8))
			k = *(*float64)(unsafe.Add(a, uint32(f)))
			switch w & 3 {
			default:
				G = Fn25648(m, k, j)
				a = m.M
				d = G
			case 1:
				H = Fn25647(m, k, j, 1)
				a = m.M
				d = base.F64_neg(H)
			case 2:
				I = Fn25648(m, k, j)
				a = m.M
				d = base.F64_neg(I)
			case 3:
				J = Fn25647(m, k, j, 1)
				a = m.M
				d = J
			}
		}
	} else {
		if uint64(o) < 1044816030 {
			d = float64(1)
		} else {
			F = Fn25648(m, l1, float64(0))
			a = m.M
			d = F
		}
	}
	m.G0 = f + 16
	l = float64(7)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(base.F64_mul(c, l), base.F64_add(z, l))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(base.F64_mul(d, l), base.F64_add(y, l))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	m.G0 = b + 32
	return g
}
func Fn18716(m *base.Module, l0 float64, l1 float64, l2 float64, l3 float64, l4 int32) int32 {
	a := m.M
	var p, q, b, r, e, s, t, f, u, v, g, w, x, y, z int32
	var l, n int64
	var A, h, i, B, C, D, E, c, o, F, j, k, G, H, I, J float64
	var d float64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 189671
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	e = Fn22911(m, 83326320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189673
	t = m.G0
	f = t - 16
	m.G0 = f
	l = int64(uint64(base.I64_reinterpret_f64(l2))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		goto d
	}
	if uint64(l) < 1045430272 {
		c = l2
		goto a
	}
	A = Fn25647(m, l2, float64(0), 0)
	a = m.M
	c = A
a:
	m.G0 = f + 16
	o = *(*float64)(unsafe.Add(a, uint32(e)+8))
	v = m.G0
	g = v - 16
	m.G0 = g
	n = int64(uint64(base.I64_reinterpret_f64(l2))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		goto e
	}
	if uint64(n) < 1044816030 {
		d = float64(1)
		goto b
	}
	F = Fn25648(m, l2, float64(0))
	a = m.M
	d = F
b:
	m.G0 = g + 16
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(base.F64_add(base.F64_mul(l1, c), base.F64_mul(o, d)), l3)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(base.F64_sub(base.F64_mul(c, o), base.F64_mul(l1, d)), l3)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 189674
	x = Fn18717(m, e, l4)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = z
		m.G0 = b + 32
		return x
	}
c:
	return 0
d:
	if 2146435071 < uint64(l) {
		goto f
	}
	u = Fn25643(m, l2, f)
	a = m.M
	h = *(*float64)(unsafe.Add(a, uint32(f)+8))
	i = *(*float64)(unsafe.Add(a, uint32(f)))
	switch u & 3 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	B = Fn25647(m, i, h, 1)
	a = m.M
	c = B
	goto a
f:
	c = base.F64_sub(l2, l2)
	goto a
i:
	E = Fn25648(m, i, h)
	a = m.M
	c = base.F64_neg(E)
	goto a
h:
	D = Fn25647(m, i, h, 1)
	a = m.M
	c = base.F64_neg(D)
	goto a
g:
	C = Fn25648(m, i, h)
	a = m.M
	c = C
	goto a
e:
	if 2146435071 < uint64(n) {
		goto j
	}
	w = Fn25643(m, l2, g)
	a = m.M
	j = *(*float64)(unsafe.Add(a, uint32(g)+8))
	k = *(*float64)(unsafe.Add(a, uint32(g)))
	switch w & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	G = Fn25648(m, k, j)
	a = m.M
	d = G
	goto b
j:
	d = base.F64_sub(l2, l2)
	goto b
m:
	J = Fn25647(m, k, j, 1)
	a = m.M
	d = J
	goto b
l:
	I = Fn25648(m, k, j)
	a = m.M
	d = base.F64_neg(I)
	goto b
k:
	H = Fn25647(m, k, j, 1)
	a = m.M
	d = base.F64_neg(H)
	goto b
}
func Fn18804(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var p, q, b, r, g, s, t, e, u, v, f, w, x int32
	var y, z, A, h, i, B, C, D, E, c, F, j, k, G, H, I float64
	var J, d, l float64
	var n, o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 190026
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	y = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	z = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	g = Fn22911(m, 83102656)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 190027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = m.G0
	e = t - 16
	m.G0 = e
	n = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		if 2146435071 < uint64(n) {
			c = base.F64_sub(l1, l1)
		} else {
			u = Fn25643(m, l1, e)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(e)+8))
			i = *(*float64)(unsafe.Add(a, uint32(e)))
			switch u & 3 {
			default:
				B = Fn25647(m, i, h, 1)
				a = m.M
				c = B
			case 1:
				C = Fn25648(m, i, h)
				a = m.M
				c = C
			case 2:
				D = Fn25647(m, i, h, 1)
				a = m.M
				c = base.F64_neg(D)
			case 3:
				E = Fn25648(m, i, h)
				a = m.M
				c = base.F64_neg(E)
			}
		}
	} else {
		if uint64(n) < 1045430272 {
			c = l1
		} else {
			A = Fn25647(m, l1, float64(0), 0)
			a = m.M
			c = A
		}
	}
	m.G0 = e + 16
	v = m.G0
	f = v - 16
	m.G0 = f
	o = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		if 2146435071 < uint64(o) {
			d = base.F64_sub(l1, l1)
		} else {
			w = Fn25643(m, l1, f)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(f)+8))
			k = *(*float64)(unsafe.Add(a, uint32(f)))
			switch w & 3 {
			default:
				G = Fn25648(m, k, j)
				a = m.M
				d = G
			case 1:
				H = Fn25647(m, k, j, 1)
				a = m.M
				d = base.F64_neg(H)
			case 2:
				I = Fn25648(m, k, j)
				a = m.M
				d = base.F64_neg(I)
			case 3:
				J = Fn25647(m, k, j, 1)
				a = m.M
				d = J
			}
		}
	} else {
		if uint64(o) < 1044816030 {
			d = float64(1)
		} else {
			F = Fn25648(m, l1, float64(0))
			a = m.M
			d = F
		}
	}
	m.G0 = f + 16
	l = float64(8)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(base.F64_mul(c, l), base.F64_add(z, l))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(base.F64_mul(d, l), base.F64_add(y, l))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	m.G0 = b + 32
	return g
}
func Fn18942(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 172870
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if h&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172872
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == j {
		goto b
	}
	d = Fn18411(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 172874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	l = Fn18232(m, c, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18952(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, r, d int32
	var s int32
	_, _ = e, p
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 738695720206336
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = 1
	h = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if h&c != 0 {
		goto b
	}
	Fn10057(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[124]))
	if l0 == j {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	if l0 == k {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[126]))
	if l0 == l {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	if l0 == n {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	if l0 == o {
		d = c
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	d = base.B2i32(l0 == q) | base.B2i32(l0 == r)
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 16
	return d
c:
	return 0
}
func Fn19051(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, d, k, l, n, o, p int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171186
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if h&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171188
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == j {
		goto b
	}
	d = Fn18411(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 171190
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto b
	}
	l = Fn18232(m, c, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19196(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9632
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	if e&d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = e | 1
	Fn19193(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9633
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9634
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn19197(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9635
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = b + 32
	return l
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19287(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l, n, o, p int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 18953
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[133]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = d | 1
	Fn19285(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18954
	i = Fn19286(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18955
	if l0 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 18956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	n = Fn1955(m, l0, l, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
}
func Fn19367(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, c, d, j, g, k, e, l, n, o, p int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80560701571074
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18759
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn1703(m, d, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18761
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	l = Fn19317(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn19593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, e, p, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122367913230337
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28492
	i = *(*int32)(unsafe.Add(a, _consts[135]))
	d = Fn19575(m, i, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28493
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = Fn23466(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28495
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	Fn22925(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o int32
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 105462
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83413896)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105463
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn20520(m, d, float64(1), l1, l2, l3, e, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105465
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	l = Fn3413(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
}
func Fn20470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o int32
	var p float64
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 159155
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83413896)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159156
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	p = *(*float64)(unsafe.Add(a, uint32(l0)+72))
	Fn20520(m, d, p, l1, l2, l3, e, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	l = Fn3413(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
}
func Fn20495(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, d, i, j, k, l, f, n, o, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 540942540996610
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125949
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if j&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 125951
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == l {
		goto b
	}
	n = Fn17680(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, b, h, c, d, i, e, j, k, l, n, o int32
	_ = l
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 125938
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 83413896)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 125939
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn20520(m, d, float64(2.5), l1, l2, l3, e, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 125941
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	l = Fn3413(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
}
func Fn20547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 125945
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 125946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967275 < uint32(l+-5011) {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	m.G0 = b + 32
	return
a:
	return
}
func Fn20605(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, b, h, c, d, i, j, k, l, f, n, o, p, q int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 441449623584770
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == e {
		goto b
	}
	d = Fn17649(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102784
	j = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if j&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102786
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == l {
		goto b
	}
	n = Fn17680(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return n
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20619(m *base.Module, l0 int32, l1 int64) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l int32
	var n, o float64
	var p int64
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102727
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn20582(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102728
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 102730
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn2380(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 102731
	o = Fn20604(m, l0, n, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = k
		p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return base.F64_mul(base.F64_add(o, float64(1)), base.F64_convert_i64_s(p))
	}
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20621(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var p, q, b, r, s, g, t, u, e, v, w, f, x, y int32
	var z, A, B, h, i, C, D, E, F, c, G, j, k, H, I, J float64
	var K, d, o float64
	var l, n int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164370
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l0 != 0 {
		goto d
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164371
	z = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	g = Fn22911(m, 83102656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	u = m.G0
	e = u - 16
	m.G0 = e
	l = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(l) {
		goto e
	}
	if uint64(l) < 1044816030 {
		c = float64(1)
		goto a
	}
	B = Fn25648(m, l1, float64(0))
	a = m.M
	c = B
a:
	m.G0 = e + 16
	w = m.G0
	f = w - 16
	m.G0 = f
	n = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		goto f
	}
	if uint64(n) < 1045430272 {
		d = l1
		goto b
	}
	G = Fn25647(m, l1, float64(0), 0)
	a = m.M
	d = G
b:
	m.G0 = f + 16
	o = float64(8)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_sub(A, base.F64_mul(c, o))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_sub(z, base.F64_mul(d, o))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	m.G0 = b + 32
	return g
c:
	return 0
e:
	if 2146435071 < uint64(l) {
		goto g
	}
	v = Fn25643(m, l1, e)
	a = m.M
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	i = *(*float64)(unsafe.Add(a, uint32(e)))
	switch v & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	C = Fn25648(m, i, h)
	a = m.M
	c = C
	goto a
g:
	c = base.F64_sub(l1, l1)
	goto a
j:
	F = Fn25647(m, i, h, 1)
	a = m.M
	c = F
	goto a
i:
	E = Fn25648(m, i, h)
	a = m.M
	c = base.F64_neg(E)
	goto a
h:
	D = Fn25647(m, i, h, 1)
	a = m.M
	c = base.F64_neg(D)
	goto a
f:
	if 2146435071 < uint64(n) {
		goto k
	}
	x = Fn25643(m, l1, f)
	a = m.M
	j = *(*float64)(unsafe.Add(a, uint32(f)+8))
	k = *(*float64)(unsafe.Add(a, uint32(f)))
	switch x & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	H = Fn25647(m, k, j, 1)
	a = m.M
	d = H
	goto b
k:
	d = base.F64_sub(l1, l1)
	goto b
n:
	K = Fn25648(m, k, j)
	a = m.M
	d = base.F64_neg(K)
	goto b
m:
	J = Fn25647(m, k, j, 1)
	a = m.M
	d = base.F64_neg(J)
	goto b
l:
	I = Fn25648(m, k, j)
	a = m.M
	d = I
	goto b
}
func Fn20622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, i, j, c, k, d, l, n, o, p int32
	_ = l
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = base.I32_div_s(l0-i, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98623
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	Fn20623(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98625
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	l = Fn3462(m, d, l2, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn21014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44641
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 82573992)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44642
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = Fn22911(m, 82577544)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44643
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1762(m, d, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44644
	Fn1637(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44645
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn21013(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn21045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p, d, q, r int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == -1 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 95600
	c = Fn21046(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95601
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95602
	k = Fn1709(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k <= j+l1 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 95603
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = Fn1702(m, c, n+l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21255(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var h, i, b, j, d, k, l, n, o, p, q, f, r, e, s, t int32
	var g, c, u, v, w, x int32
	var y, z float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if base.B2i32(n&-2 == 5774) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164171
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if q&-2 == 5774 {
		e = d
		goto c
	}
	f = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	e = f
c:
	s = 0
	t = m.G0
	g = 32
	c = t - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	y = *(*float64)(unsafe.Add(a, uint32(e)+48))
	z = Fn2114(m, y, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = z
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = c + g
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	m.G0 = b + 32
	return
d:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn21275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k int32
	var l float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169360
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = Fn21273(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169361
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169362
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169363
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = float64(0)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_mul(l, float64(0.5))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return c
}
func Fn21276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k int32
	var l float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169364
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = Fn21273(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169365
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22911(m, 83102656)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 169366
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	l = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 169367
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_mul(l, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = float64(0)
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	m.G0 = b + 32
	return c
}
func Fn21368(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, n, o, p, e, q, r int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 182222577467393
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42428
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, i+-1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 42429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if 4294967293 < uint32(n+-2517) {
		e = d
		goto b
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, d, p, q int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 374284925009920
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn1610(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	if l1 == c {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if base.B2i32(uint32(o+-45) < 134) == 0 {
		goto a
	}
	d = 89310216
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	m.G0 = b + 16
	return
b:
	return
a:
	d = 89358856
	goto c
}
func Fn21661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, e, f, l, n, o, g, p, q int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 387775417286657
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	d = Fn21503(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d&255 == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90287
	f = Fn22907(m, 82491528, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(d)
	g = f
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 90288
	n = Fn22907(m, 82491528, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
	goto d
}
func Fn21707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, g, c, k, l, n, h, o, p, q, r, f, s, t int32
	var u, d, e int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == l1 {
		d = g
		e = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	d = 0
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	m.G0 = b + 32
	return d
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&-2 != 3902 {
		d = k
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 53800
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if p&-2 == 3902 {
		f = l1
		goto c
	}
	q = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	f = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 53801
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = Fn21706(m, l0, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = base.B2i32(s == 0)
		e = u
		goto a
	}
d:
	return 0
}
func Fn21775(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, h, c, i, j, e, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91185
	c = Fn22911(m, 82576768)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91186
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = *(*int32)(unsafe.Add(a, _consts[138]))
	e = Fn21408(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91187
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1605(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.G0 = b + 32
	return o
a:
	return 0
}
func Fn21776(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, d, h, c, i, j, e, k, l, n, o int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 91189
	c = Fn22911(m, 82576768)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91190
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = *(*int32)(unsafe.Add(a, _consts[138]))
	e = Fn21408(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91191
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1605(m, c, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 91192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.G0 = b + 32
	return o
a:
	return 0
}
func Fn21991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, e, f, l, n, o, p int32
	var g int64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 874060204474372
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c = Fn22911(m, 83498592)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203509
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn22557(m, c, f, e, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 203510
	n = Fn22649(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = p
		m.G0 = b + 32
		return n
	}
a:
	return 0
}
func Fn22052(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, n, o, e, p, f, q, g, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == h {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k<<3)+16))
	if uint32(l+-8063) < 4294967294 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211818
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d+n<<3)+16))
	if 4294967293 < uint32(o+-8063) {
		f = c
		goto c
	}
	e = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e == 0 {
		goto d
	}
	f = e
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if q != 0 {
		g = 1
		goto e
	}
a:
	g = 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = r
	m.G0 = b + 32
	return g
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn22053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, e, n, f, o, d, p, q, r, g, h, i int32
	var s, t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 909764267606017
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = n << 3
	o = *(*int32)(unsafe.Add(a, uint32(e+f)+16))
	if 4294967287 < uint32(o+-8066) {
		g = c
		h = e
		i = f
		goto c
	}
	d = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	g = d
	h = r
	i = q << 3
c:
	s = *(*int32)(unsafe.Add(a, uint32(h+i)+108))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	m.G0 = b + 32
	return t
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float32) {
	a := m.M
	var d, c, e, b, f, g, h, i, j, k, l int32
	d = l3
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 8589934594
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 888607258705920
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn22241(m, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*float32)(unsafe.Add(a, uint32(l0)+44)) = l5
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	m.G0 = b + 16
	return
}
func Fn22253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, c, j, k, e, l, n int32
	var o, p float32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208271
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	d = Fn22911(m, 83491648)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	c = Fn22069(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208273
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208274
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*float32)(unsafe.Add(a, uint32(c)+60))
	p = *(*float32)(unsafe.Add(a, uint32(c)+64))
	Fn22045(m, d, e, o, p)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return d
}
func Fn22287(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, d, h, i, j, c, k, l, n, o int32
	_ = e
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 886429710286848
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	d = *(*int32)(unsafe.Add(a, _consts[139]))
	if d&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = d | 1
	Fn22289(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 206389
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 206390
	i = Fn22911(m, 82675720)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(l0-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 16
		return
	}
b:
	return
}
func Fn22690(m *base.Module, l0 int32, l1 int32) float32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o int32
	var p float32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209074
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209076
	if c == 0 {
		goto a
	}
	j = Fn22006(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209078
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = j
d:
	p = Fn21861(m, c, i, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 32
	return p
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209078
	if c == 0 {
		goto a
	}
	e = d
	goto d
b:
	return float32(0)
}
func Fn22726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p int32
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 206953
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l1 == d {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 206955
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+100))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return l
a:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn22996(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, i, b, j, c, k, l, f, d, g, n, e, o, p int32
	var q, r int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == h {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l1 < q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94957
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn22996(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != -2147483648 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94959
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = Fn22998(m, d, r)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		e = g
		goto c
	}
b:
	return 0
}
func Fn23000(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, i, b, j, c, k, l, f, d, g, n, e, o, p int32
	var q, r int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == h {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l1 < q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94960
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	k = Fn23000(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != -2147483648 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 94962
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = Fn23001(m, d, r)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
		e = g
		goto c
	}
b:
	return 0
}
func Fn23022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, c, p, g, q, d, e, h, i, f, j, k, r int32
	var s, t int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 93787
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if l1 == l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93788
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn3689(m, l1, 7)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 7 {
		goto c
	}
	d = c + g
d:
	if c == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 93790
	e = d - c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h != 0 {
		goto f
	}
	i = -7
g:
	f = 0
	if h != 0 {
		goto h
	}
	j = base.B2i32(f < e)
i:
	if j != 0 {
		goto j
	}
	k = f
k:
	Fn3904(m, l1, 5, e+k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = g
	goto d
f:
	i = 7
	goto g
h:
	j = base.B2i32(e < f)
	goto i
j:
	k = i
	goto k
}
func Fn23134(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, e, b, p, f, q, g, h, r, i, s, j, c, d int32
	var t, u, k int32
	_, _, _ = l, s, t
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	e = n
	b = o
c:
	if uint32(e) <= uint32(b) {
		g = e
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f - q
	g = f
d:
	h = 0
	r = *(*int32)(unsafe.Add(a, _consts[142]))
	i = r + -1
	*(*int32)(unsafe.Add(a, _consts[142])) = i
	if i == h {
		k = h
		goto a
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = j + 4
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0+8 <= d {
		goto b
	}
	if d == l0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = u - d
	e = g
	b = c
	goto c
a:
	return k
e:
	*(*int32)(unsafe.Add(a, _consts[140])) = c + d
	k = 1
	goto a
b:
	goto e
}
func Fn23461(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, c, q, r, d int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == e {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h+i<<3)+16))
	if uint32(j+-1) < 2 {
		goto b
	}
	d = l0
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30259
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+16))
	if uint32(n+-1) < 2 {
		c = l0
		goto c
	}
	o = Fn25607(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	c = o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = Fn24229(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto a
	}
d:
	return 0
}
func Fn24104(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, e, k, f, l, g, d, n int32
	_ = h
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 162628936663040
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c = 1
	e = *(*int32)(unsafe.Add(a, _consts[145]))
	if e&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = e | 1
	Fn23996(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37866
	f = Fn1923(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 27 < uint32(f) {
		goto d
	}
	if int32(1)<<(uint(f)%32)&134283472 != 0 {
		d = c
		goto b
	}
d:
	g = l0 + -39
	if 19 < uint32(g) {
		goto e
	}
	if int32(1)<<(uint(g)%32)&524417 != 0 {
		d = c
		goto b
	}
e:
	d = base.B2i32(l0 == 183) | base.B2i32(l0 == 8217)
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[1])) = n
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn24652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, d, c, k, l, n, o, p, g, q, h, r, e int32
	var s, t int32
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 122956323749889
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == f {
		goto c
	}
	c = Fn4067(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 28629
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		e = f
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 738 {
		h = c
		goto d
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		e = l
		goto b
	}
	h = g
d:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = r
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, d, e, h, i, j, k, c, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 517461954789377
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == h {
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.G0 = b + 32
		return j - i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120482
	c = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120483
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120484
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, d, e, h, i, j, k, c, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 517294451064833
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l1 == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == h {
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.G0 = b + 32
		return j - i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 120443
	c = Fn22911(m, 82573472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120445
	Fn22925(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n, o, p, q int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 517320220868609
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 120449
	d = h + l1
	if d < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(i <= d) {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		n = base.I32_div_s(c-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l2
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[1])) = o
		m.G0 = b + 32
		return
	}
c:
	Fn22930(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn24748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, e, p int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		d = l1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 109217
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 109218
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = c
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = base.I32_div_s(l0-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = p
	*(*int32)(unsafe.Add(a, _consts[146])) = e + 2
	m.G0 = b + 32
	return
a:
	return
}
func Fn24806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111608
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[147]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111609
	c = Fn24803(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return
}
func Fn24808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, e, i, c, j, k, l, n, o, p, q int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 111614
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[147]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = e | 1
	Fn24793(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111615
	c = Fn24802(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 111616
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = q
	m.G0 = b + 32
	return
}
func Fn25005(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, d, k, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112398
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = f | 1
	Fn24793(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112399
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112400
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112401
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return l
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25006(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, d, k, l, n int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 112402
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = f | 1
	Fn24793(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112403
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112404
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 112405
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.G0 = b + 32
	return l
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32, l4 float32) {
	a := m.M
	var I, r, b, J, d, K, L, N, O, s, P, Q, t, g, R, S int32
	var T, u, j, v, U, V, w, W, c, X, Y, Z, aa, ab, x, ac int32
	var ad, k, e, y, z, ae, af, A, l, h, B, n, o, ag, C, D int32
	var i, p, ah, E, F, ai, aj, G, ak, al, H, f, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay int32
	var az, q, aA float32
	_ = az
	I = m.G0
	r = 16
	b = I - r
	m.G0 = b
	J = m.G0
	d = J - r
	m.G0 = d
	Fn25291(m, d, l1, l2, 2)
	a = m.M
f:
	K = Fn25292(m, d)
	a = m.M
	if K != 0 {
		goto g
	}
	s = 0
h:
	m.G0 = d + 16
	if s != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = Fn25274(m, P, l1, l2, 2, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
j:
	m.G0 = b + 16
	return
i:
	t = 2
	if l2 != -1 {
		c = l2
		goto a
	}
	g = 0
	switch t {
	case 0, 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		c = g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Fn25396(m, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(Z < aa) == 0 {
		goto n
	}
	q = float32(0)
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch ab {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
		H = 0
	}
t:
	f = H
c:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = Fn25077(m, l0, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Fn25246(m, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = Fn25272(m, aq, f, base.F32_add(l3, q), l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if as < at {
		q = base.F32_add(q, aA)
		goto o
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25246(m, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25265(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto j
u:
	s = 1
	goto h
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = Fn25293(m, d)
	a = m.M
	O = Fn25139(m, L, N)
	a = m.M
	if O == 0 {
		goto f
	}
	goto u
b:
	return
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V == 0 {
		c = g
		goto a
	}
	w = 1
	W = Fn25635(m, l1+w)
	a = m.M
	c = W + w
	goto a
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if T == 0 {
		c = g
		goto a
	}
	u = 0
	j = l1 + 2
v:
	v = u + 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if U != 0 {
		u = v
		j = j + 2
		goto v
	}
	c = v
	goto a
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		c = g
		goto a
	}
	S = Fn44(m, l1+4)
	a = m.M
	c = S + 1
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+G<<2)))
	H = al
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + F
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+E<<(uint(F)%32)))))
	f = aj
	goto c
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+e))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[148]))))
	ae = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[149])))
	if 192 <= uint32(y) {
		goto w
	}
	i = e
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k+i))))
	f = p - ae + ah
	goto c
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x+ac))))
	f = ad
	goto c
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = af + -1
	if A < e {
		goto x
	}
	l = A
y:
	h = e
	B = z
	n = 0
z:
	if l != h {
		goto A
	}
	i = l
	p = n
	goto d
x:
	l = e
	goto y
e:
	i = o
	p = C
	goto d
A:
	o = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k+h))))
	C = (n + ag) << 6
	D = B + -1
	if D&255 != 0 {
		h = o
		B = D
		n = C
		goto z
	}
	goto e
	goto e
}
func Fn25096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, d int32
	var g, h, i, l int64
	j = m.G0
	b = j - 96
	m.G0 = b
	if 7 < uint32(l2) {
		goto c
	}
	if l3 == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
a:
	d = -1
b:
	m.G0 = b + 96
	return d
d:
	e = Fn34(m, l0, 1, l1, b+32)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = e
		goto a
	}
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	f = Fn26(m, l0, b+8)
	a = m.M
	if f != 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if k == 3 {
		goto e
	}
	g = 2
f:
	if uint32(l2) < 4 {
		goto g
	}
	h = g
h:
	i = h | base.I64_extend_i32_u(l2<<5&64)
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if i&l == i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 2
	goto a
e:
	g = 16384
	goto f
g:
	h = 0
	goto h
}
func Fn25190(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, b, i, j, c, k, l, d, n, o, g, p, q, r, s int32
	var e, t int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if h == f {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = m.T0[j].(func(*base.Module, int32, int32) int32)(m, i, f+542)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	return 0
a:
	return 1
b:
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l+-2))) = uint8(d)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	*(*uint8)(unsafe.Add(a, uint32(n+o+-1))) = uint8(d)
	if b == d {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	base.MemoryCopy(m, p, b, g)
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[r].(func(*base.Module, int32, int32))(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e + t
	goto a
}
func Fn25193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, f, g, h, i, c, j, d, k, l, b, n, o, e, p, q int32
	var r, s, t int32
	*(*int32)(unsafe.Add(a, uint32(l2)+276)) = 50462976
	u = *(*int32)(unsafe.Add(a, uint32(l2)+268))
	f = u + 1
	g = 2
	if uint32(g) < uint32(f) {
		h = f
	} else {
		h = g
	}
	i = l2 + 276
	c = l2 + 280
	j = h + -1
	d = 117835012
	for {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		k = j + -1
		if k != 0 {
			c = c + 4
			j = k
			d = d + 67372036
			continue
		}
		break
		break
	}
	if l1 != 0 {
		l = l2 + 275
		b = l0
		n = l1
		o = 0
		for {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(p)
			q = e + 1
			if q == 0 {
			} else {
				base.MemoryCopy(m, i, l, q)
			}
			r = o | e
			s = n + -1
			if s != 0 {
				b = b + 1
				n = s
				o = r
				continue
			}
			break
			break
		}
		t = int32(uint32(r) >> 2)
	} else {
		t = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = t
	return
}
func Fn25242(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, h, k, l, n, o, e, f, p, q int32
	var d, i, j int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
	if h != 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 2 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn25424(m, l)
	a = m.M
c:
	Fn88(m, c)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25302(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4692750811720056832
	i = 1065353216
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	j = 4575657221408423936
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	f = b + 80
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 4575657222503137280
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 12884901888
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
b:
	return
d:
	return
}
func Fn25302(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, d, B, k, b, l, e, n, o, p, q, C, f int32
	var r, D, c, s, t, u, E, F, v, w int32
	var x, y, z, A int64
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + -1
	if g != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if i == 0 {
		c = h
		goto c
	}
	j = i
	d = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	k = *(*int32)(unsafe.Add(a, uint32(B+d<<2)))
	if k == 0 {
		f = j
		goto e
	}
	b = k
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	n = base.I32_wrap_i64(x)
	o = int32(1) << (uint(n) % 32)
	Fn86(m, e-o, int32(int64(o)+int64(base.I32_wrap_i64(int64(uint64(x)>>5)))), n)
	a = m.M
g:
	if b == 0 {
		goto h
	}
	y = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	p = base.I32_wrap_i64(y)
	q = int32(1) << (uint(p) % 32)
	Fn86(m, b-q, int32(int64(q)+int64(base.I32_wrap_i64(int64(uint64(y)>>5)))), p)
	a = m.M
h:
	if l != 0 {
		b = l
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	f = C
e:
	r = d + 1
	if uint32(r) < uint32(f) {
		j = f
		d = r
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c = D
c:
	if c == 0 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	s = base.I32_wrap_i64(z)
	t = int32(1) << (uint(s) % 32)
	Fn86(m, c-t, int32(int64(t)+int64(base.I32_wrap_i64(int64(uint64(z)>>5)))), s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = 0
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if u == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.T0[u].(func(*base.Module, int32))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto k
	}
j:
	if l0 == 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	v = base.I32_wrap_i64(A)
	w = int32(1) << (uint(v) % 32)
	Fn86(m, l0-w, int32(int64(w)+int64(base.I32_wrap_i64(int64(uint64(A)>>5)))), v)
	a = m.M
a:
	return
k:
	return
}
func Fn25587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = Fn25130(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
