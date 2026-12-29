package p127

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p126"
	"math"
	"unsafe"
)

func Fn596(m *base.Module) {
	a := m.M
	var j, k, b, l, c, n, o, p, q, r, s, d, t, u, v, w int32
	var x, y, e, z, A, B, C, D, E, f, F, G, H, I, J, K int32
	var g, L, N, O, P, Q, R, h, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _ = j, ae
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115163
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 82518136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115165
	d = Fn22911(m, 82518392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(d-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[6])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115167
	e = Fn22911(m, 82518648)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(e-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[8])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115169
	f = Fn22911(m, 82518904)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(f-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, _consts[10])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115171
	g = Fn22911(m, 82519160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115172
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = base.I32_div_s(g-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115173
	h = Fn22911(m, 82519416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = base.I32_div_s(h-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, _consts[14])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 115175
	i = Fn22911(m, 82519672)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 115176
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
		Z = *(*int32)(unsafe.Add(a, _consts[15]))
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[2]))
		ac = *(*int32)(unsafe.Add(a, _consts[3]))
		ad = base.I32_div_s(i-ac, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(ab+ad))) = uint8(aa)
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
		ae = 0
		*(*int32)(unsafe.Add(a, _consts[16])) = i
		af = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = af
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, t, u, v, c, i, d, w, e, f, j, x, g int32
	var k, y, z, l, A, B, n, C, h, D, o, E, F, p, G, H int32
	var I int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114663
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if t&1 != 0 {
		goto f
	}
	Fn25031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114665
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v < 1 {
		goto c
	}
	c = (l1 + 15) & -4
	i = 0
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114666
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		p = l0
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114667
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114669
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	j = Fn24760(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114670
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114671
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	y = Fn24779(m, l0, k, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114665
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A <= l {
		goto c
	}
	c = c + 4
	i = l
	goto g
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return p
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114672
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114673
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B <= 0 {
		goto c
	}
	n = (l2 + 15) & -4
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114674
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = D | C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114675
	if l0 == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114676
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	E = Fn24753(m, l0, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	p = E
	goto d
	goto e
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, s, t, u, v, w, e, c int32
	var x, y, z, A, B, C, D, f, E, g, F, G, H, h, I, J int32
	var K, L, N, O, P, d, Q, R, S, T, U, V, W, X, i, Y int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146179
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if n&1 != 0 {
		goto b
	}
	Fn25031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146181
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = Fn24897(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146182
	r = Fn24896(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146183
	t = Fn24896(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn24812(m, p, r, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		i = l0
		goto c
	}
	e = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146184
	c = Fn24918(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146185
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	y = Fn536(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if base.B2i32(e == y) == base.B2i32(l3 == 0) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146187
	A = Fn24944(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A + l2
f:
	Fn24945(m, c, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146190
	g = Fn536(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146191
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	G = Fn24896(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 146192
	h = Fn537(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146193
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	J = Fn24896(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if G <= J {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146194
	L = Fn536(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146181
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Q = Fn24897(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146182
	S = Fn24896(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146183
	U = Fn24896(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn24812(m, Q, S, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = d
		goto d
	}
	i = d
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return i
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146189
	C = Fn24944(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C - l2
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 146195
	O = Fn537(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto h
}
func Fn785(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, j, r, s, g, t, u, v, w, x, y, z int32
	var A, B, C, h, d, D, E, F, G, k, H, e, I, i, c, J int32
	var K, L, N, O, P, Q, f, l, R, S, T, U int32
	_, _, _, _ = n, v, y, B
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128798
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = 12
	*(*int32)(unsafe.Add(a, _consts[0])) = b + q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	r = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if r&j != 0 {
		goto e
	}
	Fn25031(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128799
	g = Fn786(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128800
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = Fn24794(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128801
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	y = Fn24794(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128802
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	B = Fn24794(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128803
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128803
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	d = Fn24721(m, h, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128807
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+16))
	if G&-2 == 5414 {
		e = d
		goto g
	}
	k = Fn25607(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	e = k
g:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128809
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	c = Fn24721(m, i, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128810
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 128812
	goto b
c:
	R = Fn1247(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	l = f
	goto c
h:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = Q
	goto d
i:
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+16))
	if base.B2i32(N&-2 == 5360) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 128812
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		l = c
		goto c
	}
	O = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
	goto d
}
func Fn1188(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, w, x, c, y, z, A, n, f, e, g, d, B int32
	var h, i, C, D, j, o, E, F, G, k, H, l, p, I, q, r int32
	var J, K, L int32
	var s int64
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 654905203228676
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if w&1 != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152483
	c = Fn22911(m, 82542712)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152484
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn1189(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152485
	Fn1187(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	f = n
	e = n
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152486
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152487
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152488
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B <= e {
		goto c
	}
	h = (d+15)&-4 + f
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152489
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if C == 0 {
		q = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152490
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D <= e {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152491
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152492
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	E = Fn1190(m, c, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = E
	p = 152493
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	Fn1191(m, c, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
f:
	r = f + 4
	if r != 256 {
		f = r
		e = e + 1
		g = q
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152494
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G <= e {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 152495
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if k == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = H
	p = 152496
	goto h
}
func Fn2822(m *base.Module, l0 int32) {
	a := m.M
	var s, t, b, u, c, v, w, e, x, k, l, y, z, n, f, o int32
	var A, g, B, C, D, h, E, F, G, H, I, J, p, K, L, N int32
	var q, i, j, d, O, r, P, Q, R, S, T, U, V, W, X int32
	_, _, _, _ = s, H, K, U
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 134451
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134452
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134454
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = e
	l = x
d:
	y = Fn1709(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134456
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	o = Fn1702(m, f, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 39 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134458
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = Fn1709(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134460
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = Fn1702(m, h, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 39 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	H = Fn1586(m, c, 39)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134454
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i != 0 {
		k = i
		l = q
		goto d
	}
b:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134463
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = Fn22911(m, 82612696)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134464
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134465
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = base.I32_div_s(d-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 134467
	if j == 0 {
		goto b
	}
	U = Fn3413(m, j, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 134462
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = Fn1586(m, c, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = N
	goto f
}
func Fn3062(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, g, l, u, h, n, c, v, w, i, x, y, z int32
	var j, A, B, d, o, e, C, D, f, E, F, G, k, H, p, I int32
	var J, K, L, q, N, O int32
	_, _, _ = y, F, I
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 218635310202883
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == r {
		goto b
	}
	l = Fn2982(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50906
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50907
	c = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50908
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50909
	i = Fn1572(m, c, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50911
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	y = Fn1572(m, i, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 50912
	j = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == d {
		q = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50913
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 50914
	e = Fn22911(m, 82569200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50915
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1584(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50916
	f = Fn1572(m, e, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50917
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50918
	F = Fn1586(m, f, 91)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50919
	k = Fn1572(m, f, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50921
	if k == p {
		goto b
	}
	I = Fn1586(m, k, 93)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 50922
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	K = Fn1573(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = K
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, s, t, f, u, v, i, d, w int32
	var x, y, z, A, j, B, g, C, h, D, E, e, F, c, G, H int32
	var I, J, K, L, N, O, P int32
	_, _, _, _ = k, p, s, N
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 51551
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	p = Fn4162(m, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51552
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	s = Fn4162(m, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51553
	f = Fn22911(m, 82673568)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51554
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn4059(m, f, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51555
	i = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	d = Fn22911(m, 82652224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51556
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(d-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 51557
	j = Fn3705(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51558
	g = Fn22911(m, 82657472)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = Fn22911(m, 82632800)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51560
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn3130(m, h, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51561
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn22911(m, 82633056)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 51562
	c = Fn22911(m, 82632288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51564
	N = Fn3113(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return l0
	}
a:
	return 0
}
func Fn3157(m *base.Module) {
	a := m.M
	var p, r, b, s, d, t, u, v, f, w, x, c, y, z, g, h int32
	var A, e, B, i, j, C, q, D, k, l, E, F, n, o, G, H int32
	var I, J int32
	p = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 348205883588610
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+72))
	f = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81074
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81075
	c = Fn22907(m, 82492552, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81076
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == z {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81077
	if h < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= h {
		goto a
	}
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81078
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == B {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81079
	if j < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= j {
		goto a
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(e+j<<(uint(q)%32)))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81080
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == D {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81081
	if l < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81082
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == F {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81083
	if o < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(G <= o) {
		*(*int32)(unsafe.Add(a, uint32(e+o<<2))) = 4
		H = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, p, q, r, s, t, u, v, c, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, e, N int32
	var O, P, Q, g, R, S, T, U, h, V, W, X, i, j, Y, Z int32
	var aa, ab, ac, d, ad, ae int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l1 == f {
		d = f
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(uint32(q+-862) < 26) == 0 {
		d = n
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 3407
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if uint32(t+-862) < 26 {
		c = l1
		goto c
	}
	u = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3408
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+116))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3409
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3410
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if z != F {
		d = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3411
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+116))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		d = 1
		goto b
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3412
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+100))
	g = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3413
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+100))
	h = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	W = Fn3990(m, g, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3411
	i = 1
	j = e + i
	Y = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+116))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j < ab {
		e = j
		goto e
	}
	d = i
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ad
	m.G0 = b + 32
	return d
d:
	Fn22909(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, n, e, o, p, q, r, c, s, t, u int32
	var v, w, x, y, z, A, d, B, C, D, E, f, F, G, H, I int32
	var g, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_ = O
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2805
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2806
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+104))
	e = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2808
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+224))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2809
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2810
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2811
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2812
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2813
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+116))
	f = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2814
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	G = *(*int32)(unsafe.Add(a, _consts[21]))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<3)+140))
	g = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2815
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+100))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2810
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)+108))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, b, n, d, o, e, f, g, h, p, c, B, q, r, C int32
	var D, E, F, G, s, t, u, v, i, j, w, x, H, I, J, K int32
	var y, k, L, N, O, l, P, Q, R, S, T int32
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l2 < l1 {
		goto d
	}
	if l1 < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < l2 {
		goto c
	}
	if l1 == l2 {
		y = n
		goto e
	}
	if d <= l2 {
		i = l1
		j = l2
		goto f
	}
	o = 2
	e = l1
	f = l2 << (uint(o) % 32)
	g = l1 << (uint(o) % 32)
	h = l2
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3302
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3303
	if l2 < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B <= h {
		goto b
	}
	q = (c + 15) & -4
	r = *(*int32)(unsafe.Add(a, uint32(q+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= e {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(q+g))) = r
	s = 1
	t = e + s
	u = 4
	v = h + s
	if d != v {
		e = t
		f = f + u
		g = g + u
		h = v
		goto g
	}
	i = t
	j = d
f:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3305
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	Fn3627(m, x, i, j, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i - j + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = K
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3309
	l = Fn22911(m, 82573472)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1610(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3311
	Fn22925(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3306
	k = Fn22911(m, 82571680)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn1610(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3308
	Fn22925(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, j, p, k, q, r, c, d, e, f, A, s, B int32
	var g, C, D, t, l, h, i, n, E, F, o, G, H, u, v, w int32
	var I, J int32
	x = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 18996640350211
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == x {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4424
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4425
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4426
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if p < q {
		goto d
	}
	c = q
e:
	if c < 1 {
		goto f
	}
	d = r
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4427
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4428
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A <= e {
		goto b
	}
	s = (f+15)&-4 + d
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4429
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4430
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C <= e {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32((g+15)&-4+d)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D & B
	t = e + 1
	if c != t {
		d = d + 4
		e = t
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4431
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto a
	}
	h = l
	i = c
	n = c << 2
h:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E <= i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4432
	if c < 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F <= i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32((h+15)&-4+n))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4431
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if o != 0 {
		h = o
		i = i + 1
		n = n + 4
		goto h
	}
a:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4433
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u < v {
		goto j
	}
	w = v
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4434
	Fn3667(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return
b:
	Fn22930(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = p
	goto e
c:
	return
j:
	w = u
	goto k
}
func Fn3762(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 16015933046784
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn22911(m, 82658496)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	m.G0 = b + 16
	return c
}
func Fn4227(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, A, b, k, l, n, h, o, p, q, B, C, D, E, r, s int32
	var d, c, g, e, F, G, H, I, J, t, K, u, L, N, O, P int32
	var v, w, x, i, y, z, Q, j, R, S, T, U int32
	var V int64
	_ = B
	f = 0
	A = m.G0
	b = A - 208
	m.G0 = b
	k = b + 188
	l = b + 192
	n = -1
	h = f
	o = f
	p = f
	q = f
d:
	if n == 1 {
		d = h
		c = o
		g = p
		e = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 101840
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	Fn1612(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	d = b + 180
	c = k
	g = 0
	e = l
e:
	if g != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 101841
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 208
	return base.B2i32(F == H)
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	P = int32(m.ExcTag)
	V = int64(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(J)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if g != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 101842
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101843
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, t, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
j:
	v = int32(V)
	m.G0 = b
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	y = b + w
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q == y {
		goto m
	}
	j = 0
n:
	if j != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+204))
		S = *(*int32)(unsafe.Add(a, uint32(b)+200))
		T = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = j
		h = T
		o = S
		p = x
		q = R
		goto d
	}
	Fn95(m, i, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = z
	goto n
}
func Fn4236(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, A, b, k, l, n, h, o, p, q, B, C, D, E, r, s int32
	var d, c, g, e, F, G, H, I, t, J, u, K, L, N, O, v int32
	var w, x, i, y, z, P, j, Q, R, S, T int32
	var U int64
	_ = B
	f = 0
	A = m.G0
	b = A - 208
	m.G0 = b
	k = b + 188
	l = b + 192
	n = -1
	h = f
	o = f
	p = f
	q = f
d:
	if n == 1 {
		d = h
		c = o
		g = p
		e = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 101856
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	Fn1612(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	d = b + 180
	c = k
	g = 0
	e = l
e:
	if g != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 101857
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 208
	return F
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	O = int32(m.ExcTag)
	U = int64(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(I)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if g != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	J = 0
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 101858
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 101859
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, t, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	v = int32(U)
	m.G0 = b
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	y = b + w
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == y {
		goto m
	}
	j = 0
n:
	if j != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+204))
		R = *(*int32)(unsafe.Add(a, uint32(b)+200))
		S = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = j
		h = S
		o = R
		p = x
		q = Q
		goto d
	}
	Fn95(m, i, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = z
	goto n
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, aI, b, aJ, l, A, e, h, aK, aL, aM, B, C, i, aN, D int32
	var E, n, aO, F, G, aP, aQ, H, I, J, d, aR, aS, K, L, j int32
	var aT, N, O, o, aU, P, Q, aV, aW, R, S, T, aX, aY, U, V int32
	var k, aZ, W, X, p, a0, Y, Z, a1, a2, aa, ab, q, a3, r, ac int32
	var s, a4, f, a5, g, a6, t, a7, ad, ae, u, a8, af, ag, a9, ba int32
	var ah, ai, aj, v, bb, ak, al, w, bc, am, an, bd, be, ao, ap, x int32
	var bf, c, bg, aq, ar, y, bh, as, at, bi, bj, au, av, aw, bk, ax int32
	var ay, z, bl, az, aA, bm, bn, aB, aC, aD, bo, aE, aF, bp, aG, bq int32
	var br int32
	_, _ = aL, aR
	aH = 0
	aI = m.G0
	b = aI - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15055
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l3 == aH {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15056
	l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	h = Fn23069(m, l, A)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if B != 0 {
		i = B
		goto v
	}
	C = 83612524
	*(*int32)(unsafe.Add(a, _consts[32])) = C
	i = C
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = aM
	aN = Fn25614(m, h)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D < 1 {
		goto c
	}
	E = D
	n = 0
w:
	aO = base.I32_rem_u_s(aN+n, E)
	F = i + 4 + aO<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = Fn25615(m, aP, h)
	a = m.M
	if aQ != 0 {
		goto x
	}
	H = n + 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I <= H {
		goto c
	}
	E = I
	n = H
	goto w
j:
	Fn22909(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15060
	if J != 0 {
		goto y
	}
	d = l
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	if K != 0 {
		j = K
		goto A
	}
	L = 83612524
	*(*int32)(unsafe.Add(a, _consts[32])) = L
	j = L
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = aS
	aT = Fn25614(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N < 1 {
		goto d
	}
	O = N
	o = 0
B:
	aU = base.I32_rem_u_s(aT+o, O)
	P = j + 4 + aU<<3
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	aW = Fn25615(m, aV, d)
	a = m.M
	if aW != 0 {
		goto C
	}
	R = o + 1
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S <= R {
		goto d
	}
	O = S
	o = R
	goto B
c:
	J = 0
	goto k
x:
	J = F
	goto k
y:
	d = h
	goto z
l:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bq
	m.G0 = b + 32
	return aG
a:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = bp
	goto l
m:
	if T == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15062
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	if U != 0 {
		k = U
		goto D
	}
	V = 83612524
	*(*int32)(unsafe.Add(a, _consts[32])) = V
	k = V
D:
	*(*int32)(unsafe.Add(a, _consts[0])) = aY
	aZ = Fn25614(m, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W < 1 {
		goto e
	}
	X = W
	p = 0
E:
	a0 = base.I32_rem_u_s(aZ+p, X)
	Y = k + 4 + a0<<3
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a2 = Fn25615(m, a1, d)
	a = m.M
	if a2 != 0 {
		goto F
	}
	aa = p + 1
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab <= aa {
		goto e
	}
	X = ab
	p = aa
	goto E
d:
	T = 0
	goto m
C:
	T = P
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15063
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	if e == ac {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15064
	s = Fn1732(m, e, 47)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if s < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15065
	f = Fn1706(m, e, 0, s)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15066
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1703(m, e, s+1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15068
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = Fn25614(m, f)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad < 1 {
		goto f
	}
	ae = ad
	u = 0
G:
	a8 = base.I32_rem_u_s(a7+u, ae)
	af = t + 4 + a8<<3
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ba = Fn25615(m, a9, f)
	a = m.M
	if ba != 0 {
		goto H
	}
	ah = u + 1
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if ai <= ah {
		goto f
	}
	ae = ai
	u = ah
	goto G
o:
	if q == 0 {
		r = aX
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = a3
	goto n
e:
	q = 0
	goto o
F:
	q = Y
	goto o
p:
	if aj == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15070
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = Fn25614(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak < 1 {
		goto g
	}
	al = ak
	w = 0
I:
	bc = base.I32_rem_u_s(bb+w, al)
	am = v + 4 + bc<<3
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	be = Fn25615(m, bd, f)
	a = m.M
	if be != 0 {
		goto J
	}
	ao = w + 1
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if ap <= ao {
		goto g
	}
	al = ap
	w = ao
	goto I
f:
	aj = 0
	goto p
H:
	aj = af
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15071
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bg = Fn25614(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq < 1 {
		goto h
	}
	ar = aq
	y = 0
K:
	bh = base.I32_rem_u_s(bg+y, ar)
	as = c + 4 + bh<<3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	bj = Fn25615(m, bi, g)
	a = m.M
	if bj != 0 {
		goto L
	}
	au = y + 1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= au {
		goto h
	}
	ar = av
	y = au
	goto K
r:
	if x == 0 {
		c = 0
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bf
	goto q
g:
	x = 0
	goto r
J:
	x = am
	goto r
s:
	if aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15072
	bk = Fn25614(m, g)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax < 1 {
		goto i
	}
	ay = ax
	z = 0
M:
	bl = base.I32_rem_u_s(bk+z, ay)
	az = c + 4 + bl<<3
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	bn = Fn25615(m, bm, g)
	a = m.M
	if bn != 0 {
		goto t
	}
	aB = z + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC <= aB {
		goto i
	}
	ay = aC
	z = aB
	goto M
h:
	aw = 0
	goto s
L:
	aw = as
	goto s
u:
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15073
	aE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if aE == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 0 {
		aG = aF
		goto l
	}
	goto a
i:
	aD = 0
	goto u
t:
	aD = az
	goto u
	goto t
}
func Fn4339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, d, o, e, p, q, r, f, s, t, u, v, w int32
	var x, y, z, A, B, C, c, D, E, F, G, H, I, g, J, K int32
	var L, h, N, O, i, P, Q, R, S, T, U, V, W, X int32
	var j int64
	_, _ = k, P
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 213270896050180
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = Fn22911(m, 82682920)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	f = 2048
	s = base.I32_div_s(d-r, f)
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = base.I32_div_s(d-v, f)
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = base.I32_div_s(l0-y, f)
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 49658
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49659
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+224))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 49660
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49661
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49662
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+104))
	h = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 49664
	O = 0
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if g == O {
		goto b
	}
	P = Fn4289(m, g, h, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 49661
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+108))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, n, o, p, q, r, c, s, e, t, u, v, f int32
	var w, x, y, z, A, B, g, C, D, E, F, G, h, H, I, J int32
	var K, L, N, O, P, Q, R, i, d, S, T int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9324
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l3 == j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9325
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9326
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9327
	if base.B2i32(c&64512 == 55296) == 0 {
		goto b
	}
	e = l1 + 1
	if n <= e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9328
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+104))
	f = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l2, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9329
	if base.B2i32(f&64512 == 56320) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9330
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9331
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, c<<10&1047552|f&1023+65536)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	g = -1
g:
	d = g
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return d
c:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	if l1 <= o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9333
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+104))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if base.B2i32(F&64512 == 56320) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9334
	h = -1
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l2, l1+h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9335
	if K&64512 == 55296 {
		d = h
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9336
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+104))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto h
	}
	i = -1
i:
	d = i
	goto d
f:
	g = 2
	goto g
h:
	i = 1
	goto i
}
func Fn5529(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, q, h, e, r, s, t, u, c, v, i int32
	var w, x, y, z, A, B, C, D, f, E, F, G, H, j, I, k int32
	var g, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _ = l, L
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104994
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104995
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104997
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	e = Fn15302(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104999
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105000
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105001
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105002
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	f = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105004
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-4975) < 2 {
		k = f
		goto f
	}
	j = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
f:
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105005
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	J = Fn5523(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105007
	if d == 0 {
		goto b
	}
	L = Fn3413(m, d, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105001
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5542(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, q, h, e, r, s, t, u, c, v, i int32
	var w, x, y, z, A, B, C, D, f, E, F, G, H, j, I, k int32
	var g, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _ = l, L
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 104980
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104983
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	e = Fn15302(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104985
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+224))
	c = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104986
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104987
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+108))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104988
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+104))
	f = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104990
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+16))
	if uint32(H+-4975) < 2 {
		k = f
		goto f
	}
	j = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
f:
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104991
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	J = Fn5523(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104993
	if d == 0 {
		goto b
	}
	L = Fn3413(m, d, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104987
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return d
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5585(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, e, f, v, w, x, g, y, h, k, z, l, A int32
	var n, i, B, C, o, d, D, j, p, E, F, G, q, H, I, J int32
	var c, r, K, L, N, O, P, Q, R, S int32
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 72855530242051
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == s {
		goto b
	}
	f = Fn17649(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16964
	w = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if w&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16966
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if g == y {
		goto b
	}
	k = Fn9364(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16968
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if h == 0 {
		goto b
	}
	l = Fn18232(m, h, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16970
	if f == n {
		goto b
	}
	i = Fn17680(m, f, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16972
	C = 0
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if i == C {
		goto b
	}
	d = Fn17681(m, i, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16973
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16975
	p = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+100))
	q = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16976
	I = Fn12394(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16977
	r = Fn12394(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16979
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if c == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+184))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return P
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn5849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, b, h, f, u, v, i, d, w, j, x, y, z, c, A int32
	var B, C, D, E, F, G, H, I, J, e, K, L, N, O, P, k int32
	var l, Q, n, o, p, R, S, q, T, r, s, U int32
	g = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137747
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l1 == g {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if f == 0 {
		r = g
		s = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137748
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if u&1 != 0 {
		goto e
	}
	Fn19281(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137749
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	d = Fn18007(m, f, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137751
	if d == j {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+224))
	c = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137752
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137753
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+108))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		q = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137754
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+104))
	e = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137755
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137757
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	m.G0 = b + 32
	return r
a:
	return 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = q
	s = T
	goto c
h:
	q = 1
	goto d
g:
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if base.B2i32(uint32(P+-1) < 2) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137757
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	o = k
	p = e
j:
	R = Fn1714(m, p, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto f
	}
	goto h
i:
	l = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137757
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if l == 0 {
		goto b
	}
	o = n
	p = l
	goto j
}
func Fn5911(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, e, k, v, l, w, n, o, x, c, y int32
	var z, f, A, B, d, C, D, E, F, g, G, h, H, p, I, i int32
	var J, K, L, N, O, P, Q int32
	var q int64
	_, _, _ = r, D, K
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 452384610320388
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	j = Fn1568(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105330
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105331
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	v = *(*int32)(unsafe.Add(a, uint32(e)+48))
	l = Fn1583(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105332
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = Fn1583(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105333
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	c = Fn22911(m, 82569200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105334
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105335
	f = Fn1572(m, c, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105337
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	d = Fn1572(m, f, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105338
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105339
	D = Fn1626(m, d, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105340
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	g = Fn1572(m, d, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105342
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105344
	if h == p {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	i = Fn1572(m, h, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 105346
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i == 0 {
		goto b
	}
	K = Fn1572(m, i, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 105347
	N = Fn1573(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return N
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, b, g, c, w, x, y, z, f, A, B, C, D, h, d int32
	var E, i, j, F, e, G, H, I, J, k, K, l, L, N, n, o int32
	var O, p, q, P, Q, R, S, r, s, T int32
	var t int64
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l1 == u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162676
	c = Fn6209(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+196))
	f = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if B&1 != 0 {
		goto d
	}
	Fn18312(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162681
	D = 0
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if f == D {
		goto b
	}
	d = Fn17680(m, f, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162682
	if d == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162683
	j = Fn17999(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	e = Fn6209(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162686
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+176))
	k = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162687
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	l = Fn17976(m, d, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162688
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = Fn6209(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162689
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	P = Fn12502(m, l1, l, n, o, j, q, p, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = R
	s = P
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	m.G0 = b + 48
	return s
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	r = g
	s = S
	goto e
a:
	return 0
}
func Fn6270(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, r, h, c, s, t, u, d, v, w, x, y, n int32
	var z, i, A, B, e, C, D, E, F, G, H, I, j, J, K, k int32
	var f, L, N, O, P, Q, R, S, l, T, U, g, V, W int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if r == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157863
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	c = Fn3477(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157865
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(t < u) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157866
	d = Fn3478(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6771) {
		i = d
		goto f
	}
	n = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	i = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157869
	A = Fn6211(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157870
	e = Fn6211(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+132))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		g = D
		goto c
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157873
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	J = Fn6211(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157875
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k == 0 {
		goto b
	}
	f = Fn6211(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157877
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+132))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		g = N
		goto c
	}
e:
	g = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 157879
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	T = Fn6192(m, l)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		g = T
		goto c
	}
a:
	return 0
}
func Fn6327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, x, b, y, f, c, z, A, B, d, C, D, E, F, j, G int32
	var k, H, I, J, e, l, n, o, p, q, r, s, K, t, L, g int32
	var N, u, v, O, P, Q, R int32
	var h, w int64
	i = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 678183925973000
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == i {
		goto b
	}
	c = Fn3477(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157903
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157904
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(A < B) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157905
	d = Fn3478(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+16))
	if 4294967293 < uint32(F+-6771) {
		k = d
		goto e
	}
	j = Fn25607(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = j
e:
	Fn6197(m, k, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157904
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I < J {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157910
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if e == 0 {
		goto b
	}
	s = Fn12303(m, e, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157912
	if l1 == 0 {
		goto b
	}
	t = Fn6750(m, l1, q, p, o, n, l, e, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = b + 28
	w = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = w
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = w
	N = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 157913
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	O = Fn6199(m, l0, l1, t, u, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 48
	return O
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, r, b, s, t, u, v, w, x, c, i, y, e, z, f, g int32
	var j, A, B, C, h, D, k, E, l, F, G, n, H, o, I, J int32
	var K, p, L, N int32
	var q int64
	d = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 308395831721989
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == d {
		c = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 1454 {
		c = l1
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71805
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71806
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	i = 0
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	e = Fn15667(m, l3, y, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71808
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71810
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	j = Fn12281(m, g, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71811
	B = Fn8461(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return p
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71812
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	k = Fn15667(m, l3, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71814
	l = Fn5530(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71815
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	n = Fn15667(m, l3, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71816
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = Fn12457(m, l, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71817
	J = Fn6043(m, c, k, h, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = J
	goto e
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, r, b, s, t, u, v, w, x, c, i, y, e, z, f, g int32
	var j, A, B, C, h, D, k, E, l, F, G, n, H, o, I, J int32
	var K, p, L, N int32
	var q int64
	d = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 308653529759749
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if l1 == d {
		c = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+16))
	if v&-2 == 1454 {
		c = l1
		goto c
	}
	w = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71866
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	i = 0
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	e = Fn15667(m, l3, y, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		h = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71868
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71870
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	j = Fn12281(m, g, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 71871
	B = Fn8461(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 48
	return p
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71872
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	k = Fn15667(m, l3, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71874
	l = Fn5530(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71875
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	n = Fn15667(m, l3, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71876
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	o = Fn12457(m, l, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 71877
	J = Fn6043(m, c, k, h, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = J
	goto e
}
func Fn6922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, c, v, w, j, g, k, l, d, x, h, e, y int32
	var z, A, B, C, D, f, n, E, o, F, p, G, H, q, i, I int32
	var J int32
	var r int64
	_ = H
	s = 0
	t = m.G0
	b = t - 64
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 875121061396484
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l1 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn6894(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203757
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 831552913145857
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	if g == w {
		goto b
	}
	k = j
	l = g
	d = 0
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if x <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203759
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	e = Fn3618(m, h, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203760
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto f
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203761
	n = Fn6919(m, l1, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if f == 0 {
		goto b
	}
	o = Fn12188(m, f, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203764
	if c == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203765
	Fn6920(m, c, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 203757
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	H = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 831552913145857
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i != 0 {
		k = q
		l = i
		d = d + 1
		goto d
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 64
	return c
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-3847) < 2 {
		f = e
		goto c
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto c
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, b, w, g, l, x, e, y, n, z, A, B, o, C, c int32
	var D, h, E, F, G, p, H, I, J, K, L, i, q, N, O, P int32
	var d, r, Q, f, R, S, T, U, s, V, j, W, t, X, Y, Z int32
	var k, aa, ab int32
	_, _, _ = u, O, Y
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 561979290812419
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	l = Fn2054(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130848
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto b
	}
	e = Fn4287(m, g, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130849
	if e == n {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if B&-2 == 830 {
		d = e
		goto c
	}
	o = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 130850
	c = Fn22911(m, 82682920)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130851
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	h = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	p = 2048
	H = base.I32_div_s(c-G, p)
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(c-K, p)
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130852
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = Fn2054(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	if i == 0 {
		goto b
	}
	O = Fn4289(m, i, q, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130855
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = Fn2054(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130856
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	f = Fn4287(m, d, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130857
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+16))
	if 4294967293 < uint32(U+-6335) {
		k = f
		goto d
	}
	s = Fn25607(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 0 {
		k = s
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130858
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn22911(m, 82840104)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130859
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = Fn2054(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 130860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Y = Fn4289(m, d, t, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = j
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = aa
	m.G0 = b + 32
	return k
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7796(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, r, b, s, g, d, t, u, v, w, c, x, y, z, A, B int32
	var C, h, D, E, F, e, G, H, I, J, k, K, l, f, L, N int32
	var O, P, n, Q, o, p, i, R, S, T, U, V, q, W, X int32
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 562121024733186
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == j {
		goto b
	}
	d = Fn4308(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130881
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130882
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130883
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	q = 2147483647
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = 2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130884
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	e = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130887
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if J&-2 == 830 {
		l = e
		goto f
	}
	k = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
f:
	f = Fn4304(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 130889
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<3)+16))
	if P&-2 == 738 {
		o = f
		goto g
	}
	n = Fn25607(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = n
g:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130890
	if h < p {
		goto h
	}
	i = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 130883
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(R+S<<3)+108))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		h = i
		goto e
	}
	q = i
	goto d
h:
	i = h
	goto i
}
func Fn7926(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var Y, Z, b, aa, E, F, n, G, ab, j, H, o, I, ac, ad, J int32
	var ae, af, ag, ah, p, ai, aj int32
	var f, K, L, c, d, N, O, e, k, q, l, P, Q, g, r, s float64
	var R, S, T, t, u, h, U, V, W, v, w, ak, x, y, z, X float64
	var al, am float64
	var i, A, B, C, D int64
	_ = Y
	Y = 0
	f = float64(0)
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	if base.F64_ne(f, f) != 0 {
		L = f
		goto f
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	c = l1
n:
	d = float64(0)
	if base.F64_ne(d, d) != 0 {
		O = d
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto d
	}
	e = l2
o:
	if base.F64_ne(c, c) != 0 {
		goto h
	}
	if base.F64_ne(e, e) != 0 {
		goto h
	}
	if base.F64_eq(c, e) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103260
	k = base.F64_div(base.F64_sub(e, c), float64(5))
	i = base.I64_reinterpret_f64(k)
	if 4503599627370496 <= i {
		goto q
	}
	E = base.F64_eq(k, float64(0))
	if E != 0 {
		goto r
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
s:
	if E != 0 {
		l = q
		goto a
	}
	if i < 0 {
		l = q
		goto a
	}
	C = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(k, float64(1.8014398509481984e+16)))) >> 32)
	n = -1077
	D = i & 4294967295
i:
	G = base.I32_wrap_i64(C) + 614242
	P = base.F64_convert_i32_s(int32(uint32(G)>>20) + n)
	Q = base.F64_mul(P, float64(0.30102999566361177))
	g = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(G&1048575+1072079006)<<32|D), float64(-1))
	r = base.F64_mul(g, base.F64_mul(g, float64(0.5)))
	s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(g, r)) & -4294967296)
	R = float64(0.4342944818781689)
	S = base.F64_mul(s, R)
	T = base.F64_add(Q, S)
	t = base.F64_div(g, base.F64_add(g, float64(2)))
	u = base.F64_mul(t, t)
	h = base.F64_mul(u, u)
	U = base.F64_add(base.F64_sub(base.F64_sub(g, s), r), base.F64_mul(t, base.F64_add(r, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	V = base.F64_add(T, base.F64_add(base.F64_add(S, base.F64_sub(Q, T)), base.F64_add(base.F64_mul(U, R), base.F64_add(base.F64_mul(P, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(U, s), float64(2.5082946711645275e-11))))))
t:
	W = Fn1564(m, float64(10), base.F64_add(base.F64_floor(V), float64(-1)))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103261
	if base.F64_eq(W, float64(0)) != 0 {
		goto u
	}
	v = W
v:
	if base.F64_eq(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	w = v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103262
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if j == ab {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if H < 1 {
		goto k
	}
	o = (j + 19) & -8
	I = H
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103263
	ak = *(*float64)(unsafe.Add(a, uint32(o)))
	x = base.F64_mul(w, ak)
	y = base.F64_mul(x, base.F64_floor(base.F64_div(c, x)))
	z = base.F64_add(base.F64_mul(x, float64(5)), y)
	if base.F64_ge(z, e) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103264
	if base.F64_eq(base.F64_abs(y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103265
	if base.F64_eq(base.F64_abs(z), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103266
	ac = Fn7925(m, l0, y, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	p = ac
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = ai
	m.G0 = b + 32
	return p
f:
	c = L
	goto n
c:
	if base.F64_le(f, l1) != 0 {
		goto z
	}
	K = l1
A:
	L = K
	goto f
z:
	K = f
	goto A
g:
	e = O
	goto o
d:
	if base.F64_ge(d, l2) != 0 {
		goto B
	}
	N = l2
C:
	O = N
	goto g
B:
	N = d
	goto C
x:
	Fn22909(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = Fn7925(m, l0, c, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	p = ag
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103269
	goto m
p:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 103268
	al = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	am = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	ae = Fn7925(m, l0, al, am)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	p = ae
	goto l
a:
	V = l
	goto t
q:
	if 9218868437227405311 < uint64(i) {
		l = k
		goto a
	}
	A = i & 4294967295
	F = -1023
	B = int64(uint64(i) >> 32)
	if B != 1072693248 {
		C = B
		n = F
		D = A
		goto i
	}
	if A != 0 {
		C = B
		n = F
		D = A
		goto i
	}
	l = float64(0)
	goto a
r:
	q = math.Float64frombits(uint64(0xfff0000000000000))
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103267
	goto m
u:
	v = float64(5e-324)
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 103261
	X = base.F64_mul(w, float64(10))
	if base.F64_eq(base.F64_abs(X), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		w = X
		goto w
	}
	goto j
e:
	J = I + -1
	if J != 0 {
		o = o + 8
		I = J
		goto y
	}
	goto k
b:
	return 0
}
func Fn7996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, g, t, d, u, v, k, w, e int32
	var x, y, h, z, A, i, B, j, C, l, D, E, F, G, H, I int32
	var f, J, K int32
	var L, N, O, P float64
	_ = D
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 589441311703043
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == n {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if q != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if r != 0 {
		goto d
	}
	f = 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 48
	return f
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137242
	s = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 589437016735744
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4
	if l1 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	L = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	N = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	g = Fn7980(m, base.F64_div(base.F64_mul(L, float64(100)), N))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137243
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if u == 0 {
		f = g
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137245
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	O = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	k = Fn8095(m, O)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137246
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	e = Fn22911(m, 82569200)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137247
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1584(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137248
	h = Fn1572(m, e, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137250
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[52]))
	i = Fn1572(m, h, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137252
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn1572(m, i, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 137254
	if j == l {
		goto b
	}
	D = Fn1586(m, j, 41)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137255
	F = Fn1573(m, e)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		f = F
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137257
	P = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	H = Fn8095(m, P)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto c
}
func Fn8013(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, d, p, q, e, r, c, s, t, u, h, v, w int32
	var f, x, y, z, A, B, C, D, E, F, G, g, H, I, J, K int32
	var L, i, N, O int32
	var j int64
	var P, Q, k float64
	_ = K
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 589733369479173
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	d = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137309
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn3419(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137310
	if l0 == 0 {
		goto b
	}
	P = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137311
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = Fn8083(m, l0, base.F64_sub(P, Q), e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137312
	c = Fn22911(m, 82854904)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if t&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137314
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	v = Fn25510(m, 82571160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = Fn22907(m, v, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137315
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	y = Fn1980(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(f-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32((f+15)&-4))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137316
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	F = Fn2193(m, h, E, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_div(base.F64_convert_i32_u(e), float64(5))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = k
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(c-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137319
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if d == g {
		goto b
	}
	K = Fn3413(m, d, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = e + 1
	if i != 6 {
		e = i
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 48
	return d
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, e, r, s, t, u, g, h, v int32
	var w, i, x, f, y, d, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, j, N, O, P, Q, R, S int32
	_, _, _, _, _, _ = k, v, E, G, K, N
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63046
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63048
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63049
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	e = Fn15667(m, l2, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[57]))
	t = Fn1736(m, e, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63052
	if t != 0 {
		goto c
	}
	g = 42156
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	v = Fn1723(m, c, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63053
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	f = Fn15667(m, l2, x, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63055
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	d = Fn2179(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63056
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63057
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	B = Fn1952(m, d, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63058
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63059
	G = Fn1723(m, c, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63060
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	j = I
f:
	N = Fn1723(m, c, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63063
	P = Fn1573(m, c)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return P
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = 42152
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63061
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	K = Fn1723(m, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63062
	j = d
	goto f
}
func Fn8490(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, l, n, f, o, p, q, c, r, s, t, u, v int32
	var w, x, d, e, y, z, A, B, g, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, h int32
	var Z, aa, ab int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65823
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = Fn25522(m, 82869304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = Fn1569(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	p = Fn25510(m, 83183456)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65825
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	s = Fn15630(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(u)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65826
	e = Fn22911(m, 83202184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65827
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	A = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn15624(m, e, 1, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65828
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	F = Fn15626(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65829
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	N = Fn18058(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65830
	T = Fn15631(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = base.I32_div_s(c-X, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(W+Y))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65831
	h = Fn15228(m, f, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65832
	Fn9042(m, l0, h)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = ab
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn8808(m *base.Module) {
	a := m.M
	var j, k, b, l, n, o, d, p, q, r, s, e, t, g, u, v int32
	var w, h, x, y, z, c, A, B, C, D, E, F, G, f, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, i, U, V, W, X int32
	_, _ = j, W
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84194
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn25510(m, 82575928)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32((d+15)&-4))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84195
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	r = Fn3469(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 84196
	e = Fn22911(m, 82885208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84197
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	g = *(*int32)(unsafe.Add(a, _consts[69]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = g | 1
	Fn8808(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84198
	v = Fn25522(m, 82885208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = Fn1569(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84199
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	y = Fn25510(m, 83183456)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn22907(m, y, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	B = Fn15630(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(c-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(D)
	f = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84201
	H = Fn15626(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = base.I32_div_s(c-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84202
	O = Fn15631(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = base.I32_div_s(c-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84203
	i = Fn15228(m, h, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 84204
	Fn9042(m, e, i)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		W = 0
		*(*int32)(unsafe.Add(a, _consts[70])) = e
		X = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = X
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, h, t, i, u, d, v, w, x, e, y int32
	var f, z, j, A, B, k, C, l, n, D, E, o, F, G, H, I int32
	var J, K, L, N, O, P int32
	var g int64
	_, _, _ = p, A, J
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 358019883859974
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83359
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83360
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	i = Fn15667(m, l2, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83362
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83363
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	e = Fn1572(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83365
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	if e == 0 {
		goto b
	}
	f = Fn1572(m, e, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83367
	if f == j {
		goto b
	}
	A = Fn1586(m, f, 34)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	k = Fn1573(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83370
	if h == l {
		goto b
	}
	n = Fn9157(m, b, l2, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83371
	Fn1721(m, c, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83372
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	F = *(*int32)(unsafe.Add(a, _consts[73]))
	G = Fn15667(m, l2, F, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 83373
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 83374
	L = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 48
		return L
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9451(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, e, r, s, j, c, t, u, v, h, w, k, x int32
	var y, d, z, A, f, B, C, D, E, F, G, g, i, l, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var n int64
	_ = N
	o = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 490949121671173
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114311
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	if j == 0 {
		goto b
	}
	c = Fn3477(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114312
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114313
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(u < v) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114314
	h = Fn3478(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	k = 0
	if h == k {
		f = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+16))
	if base.B2i32(uint32(d+-1) < 7076)&base.B2i32(uint32(d+-841) < 4294966458)&(base.B2i32(uint32(d+-964) < 4294967179)&base.B2i32(uint32(d+-3637) < 4294964629))&base.B2i32(uint32(d+-3983) < 4294966952)&(base.B2i32(uint32(d+-6483) < 4294964798)&base.B2i32(uint32(d+-7075) < 4294966706)) != 0 {
		f = h
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114316
	B = Fn9440(m, b, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114317
	D = Fn9443(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114319
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114321
	l = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+128))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, i, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114323
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	if e == 0 {
		goto b
	}
	N = Fn3413(m, e, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114313
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P < Q {
		goto e
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 114318
	F = Fn9448(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto g
}
func Fn9463(m *base.Module) {
	a := m.M
	var q, r, b, s, j, t, u, e, v, c, w, k, x, f, y, l int32
	var z, A, n, o, B, d, C, D, E, g, F, G, h, H, I, i int32
	var J, K, L, N, O int32
	var p int64
	_ = N
	q = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 473034813079557
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	if j&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = j | 1
	Fn9463(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110138
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	e = Fn5116(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110139
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	c = Fn5126(m, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110140
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	k = Fn5133(m, e, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110141
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	f = Fn5127(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110142
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	l = Fn5133(m, k, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	A = *(*int32)(unsafe.Add(a, _consts[77]))
	n = -1
	o = Fn5102(m, A, 0, l, 1, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	d = Fn5114(m, 45)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110145
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	Fn5103(m, e, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110146
	Fn5103(m, c, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110147
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = Fn5137(m, d, -536870869)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn5103(m, d, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110149
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	i = Fn5117(m, H, I, 1, 3, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 110150
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	Fn5103(m, g, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 110151
	Fn5103(m, i, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 0
		*(*int32)(unsafe.Add(a, _consts[80])) = o
		O = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn9897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, r, b, s, d, t, u, v, n, w, e, x, y, z, g, A int32
	var c, B, h, i, f, C, j, D, E, k, F, G, o, H, I int32
	var p, J, q, K float64
	l = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 754810437500930
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == l {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+152))
	n = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175745
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(x+y<<3)+152))
	g = m.T0[z].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175747
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	c = Fn13584(m, g, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175748
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = Fn18206(m, i, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175750
	j = Fn22911(m, 83101624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if f == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175752
	J = *(*float64)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13485(m, j, base.F64_add(p, p), J)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = j
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175753
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn22911(m, 83101624)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if c == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175755
	K = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13485(m, k, base.F64_add(q, q), base.F64_add(K, float64(10)))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = k
	goto d
}
func Fn10288(m *base.Module) {
	a := m.M
	var p, r, b, s, d, t, u, v, f, w, x, c, y, z, g, h int32
	var A, e, B, i, j, C, q, D, k, l, E, F, n, o, G, H int32
	var I, J int32
	p = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 797077210660866
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+72))
	f = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185585
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185586
	c = Fn22907(m, 82492552, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185587
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == z {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185588
	if h < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= h {
		goto a
	}
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185589
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == B {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185590
	if j < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= j {
		goto a
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(e+j<<(uint(q)%32)))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185591
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == D {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185592
	if l < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 185593
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == F {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 185594
	if o < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(G <= o) {
		*(*int32)(unsafe.Add(a, uint32(e+o<<2))) = 4
		H = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn11378(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, c, r, s, t, u, v, w, x, y, g int32
	var e, z, A, B, d, C, f, D, E, F, h, G, H, I, i, J int32
	var K, L, N, O, P, Q, j, R, S, T, U, V, W, X, Y, Z int32
	var k int64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 546534588416004
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = Fn25510(m, 82509136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn22907(m, p, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127251
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	t = Fn11379(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	g = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127252
	e = Fn22911(m, 82510928)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127253
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	A = Fn25510(m, 82509136)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn22907(m, A, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn22911(m, 82509392)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn413(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = base.I32_div_s(d-H, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(G+I))) = uint8(h)
	i = (d + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	K = Fn11379(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = base.I32_div_s(d-P, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127257
	j = Fn409(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127258
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn434(m, e, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = base.I32_div_s(c-V, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(U+W))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 127259
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	X = Fn409(m, c)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 32
		return X
	}
a:
	return 0
}
func Fn11563(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, y, f, z, A, c, B, l, g, n, o, d, h, i int32
	var e, p, q, C, r, D, E, F, G, H, j, k, I, s, J, K int32
	var L, N, O, P, t, u, Q, R, S, T, U int32
	var v int64
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545246098227204
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if l0 == w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126951
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn25510(m, 82509136)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn22907(m, z, f<<1+-1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f < 1 {
		goto d
	}
	l = 15
	g = -4
	n = (c + l) & g
	o = 0
	d = o
	h = (l0 + l) & g
	i = n + g
	e = o
e:
	p = 0
	if d == p {
		j = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126952
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	q = Fn415(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = e + -1
	if r < 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= r {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126954
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k = Fn22911(m, 82509392)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126955
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126956
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn413(m, k, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126957
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if d == 1073741824 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K <= j {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = base.I32_div_s(c-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	t = 2
	*(*int32)(unsafe.Add(a, uint32(n+j<<(uint(t)%32)))) = k
	u = d + 1
	if f != u {
		d = u
		h = h + 4
		i = i + 8
		e = e + t
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 126958
	Q = Fn409(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return Q
b:
	Fn22930(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, b, o, p, q, r, s, t, c, u, v, w, x, y, d int32
	var e, z, i, A, f, B, C, D, h, E, F, G, j, H, I, J int32
	var k, K, L, N, O, P, Q, l, R, S int32
	_ = F
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127968
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l2 == g {
		c = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-6021) < 8 {
		c = l2
		goto c
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127969
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l3 == 0 {
		d = g
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1) < 2 {
		d = l3
		goto d
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127970
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127971
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	e = Fn10754(m, l1, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127972
	i = Fn1583(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127973
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	f = Fn22911(m, 82569200)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127974
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1584(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127975
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	h = Fn1572(m, f, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	F = Fn1572(m, h, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127978
	j = Fn1573(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127979
	I = Fn8458(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = I
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return l
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 127981
	if c == k {
		goto b
	}
	if c == e {
		goto g
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(c-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 127982
	P = Fn8460(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = P
	goto f
}
func Fn11734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, i, h, u, v, d, w, x, c, e, y int32
	var j, z, k, A, B, C, f, g, D, l, E, n, F, G, H, o int32
	var I, J int32
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	if l2 == s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186569
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186571
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == t {
		goto b
	}
	u = Fn2979(m, h, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		c = d
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186573
	if d == 0 {
		goto b
	}
	w = Fn2911(m, d, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186574
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186575
	e = Fn2919(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn11732(m, l0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186577
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186578
	k = Fn2961(m, e, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186579
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	B = Fn11697(m, k, e, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = B
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return o
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186580
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186581
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186582
	g = Fn2919(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186583
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	l = Fn11732(m, l0, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186584
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186585
	n = Fn2961(m, g, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186586
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	G = Fn11696(m, g, n, l)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		o = G
		goto e
	}
a:
	return 0
}
func Fn12148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, n, b, o, e, p, q, c, r, s, t, d, f, g, u, v int32
	var w, x, y, z, A, j, B, h, C, D, k, l, E, F, G, H int32
	var I, J, K, L, N int32
	var O, P, Q, R float64
	_ = p
	i = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 398036094156802
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == i {
		goto a
	}
	p = Fn3413(m, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92676
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	if r == s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < 1 {
		goto d
	}
	d = (c + 19) & -8
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92683
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92684
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u <= f+1 {
		goto c
	}
	P = *(*float64)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92686
	if g == 0 {
		goto a
	}
	v = Fn13481(m, g, O, P)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(l0-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92682
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = f + 2
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < B {
		d = d + 16
		f = j
		goto f
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92677
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92678
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= 5 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92679
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= 6 {
		goto c
	}
	k = (c + 19) & -8
	Q = *(*float64)(unsafe.Add(a, uint32(k)+40))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92681
	if h == l {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(k)+48))
	E = Fn13481(m, h, Q, R)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(l0-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	goto d
}
func Fn12463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, o, p, q, r, h, s, d, t, i, u, v, w, x int32
	var c, y, e, z, A, j, B, C, D, E, F, G, H, f, I, J int32
	var K, L, N, O int32
	var P, k, l float64
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 186757
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l1 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186758
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+184))
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	d = Fn13616(m, l0, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186761
	P = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	i = Fn12062(m, base.F64_mul(P, float64(0.5)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186764
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	z = Fn1709(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186765
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = Fn12456(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186766
	k = float64(0)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	D = Fn13717(m, float64(1), k, k, j, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186769
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+120))
	m.T0[K].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 186767
	l = float64(0)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	G = Fn13716(m, float64(1), l, l, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
	goto d
}
func Fn12509(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, j, p, q, r, s, t, u, v, f, w, x, y int32
	var g, z, A, B, c, k, C, i, D, E, F, d, G, h, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, e, U, V int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41308
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	if j&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = j | 1
	Fn12459(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41309
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41310
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+116))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 2 {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41312
	f = Fn3477(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41313
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41314
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if x < y {
		goto g
	}
	e = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = h
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41315
	g = Fn3478(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41318
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if base.B2i32(uint32(c+-1) < 7076)&base.B2i32(uint32(c+-841) < 4294966458)&(base.B2i32(uint32(c+-964) < 4294967179)&base.B2i32(uint32(c+-3637) < 4294964629))&base.B2i32(uint32(c+-3983) < 4294966952)&(base.B2i32(uint32(c+-6483) < 4294964798)&base.B2i32(uint32(c+-7075) < 4294966706)) != 0 {
		i = g
		goto h
	}
	k = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	i = k
h:
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+68))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41319
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41320
	h = 1
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	I = Fn1952(m, d, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41321
	K = *(*int32)(unsafe.Add(a, _consts[96]))
	L = Fn1952(m, d, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41322
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	P = Fn2169(m, d, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41323
	R = *(*int32)(unsafe.Add(a, _consts[98]))
	S = Fn2169(m, d, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	goto d
	goto d
}
func Fn12518(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, v, b, w, f, o, p, c, g, d, x, y, z, A, q, B int32
	var r, C, D, h, E, e, F, s, G, H, i, j, t, I, J, k int32
	var K, L, u, N, l, O, P, Q int32
	_ = I
	n = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 762459774255106
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o == 0 {
		goto d
	}
	p = o
e:
	c = p + -1
	if c < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177526
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	d = Fn3618(m, g, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-7067) {
		r = d
		goto g
	}
	q = Fn25607(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	r = q
g:
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	if C != D {
		p = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177529
	h = Fn22911(m, 82646704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177530
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177532
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = Fn3496(m, e, c, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177533
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Fn3617(m, h, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177534
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	j = i
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if t <= c {
		u = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177535
	I = Fn3624(m, j, t+-1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177534
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		j = k
		goto h
	}
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177536
	l = Fn22911(m, 82587408)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177537
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn1610(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177538
	Fn22925(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return u
f:
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	u = L
	goto c
a:
	return 0
}
func Fn12565(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, r, b, s, d, t, e, u, v, w, x, c, y, z, A, B int32
	var C, D, E, F, G, f, H, k, I, J, l, K, L, n, o, N int32
	var O, P, Q, R, g, S, T, U, V int32
	var h, p, i, q float64
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 694771089670146
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == j {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161766
	e = Fn4076(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161769
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161770
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	q = float64(1.7976931348623157e+308)
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161774
	g = Fn22911(m, 82587408)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1610(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161776
	Fn22925(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
d:
	h = float64(1.7976931348623157e+308)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161771
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 161773
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(k+I<<3)+16))
	if 4294967293 < uint32(J+-6497) {
		n = f
		o = k
		goto g
	}
	l = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	n = l
	o = L
g:
	p = *(*float64)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 161770
	if base.F64_gt(h, p) != 0 {
		goto h
	}
	i = h
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(o+N<<3)+108))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		h = i
		goto f
	}
	q = i
	goto e
h:
	i = p
	goto i
}
func Fn12624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, C, i, d, D, E, F, f, G, o, H, p, e, j int32
	var I, J, K, q, r, s, L, g, N, O, P, k, Q, R, S, T int32
	var t, u, c, v, h, w, x, l, U, y, z, A float64
	n = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 832514985820162
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == n {
		goto b
	}
	d = Fn3477(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193836
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193837
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E < F {
		goto f
	}
	t = float64(0)
	z = t
	A = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193843
	k = Fn22911(m, 83101624)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193844
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn13485(m, k, A, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return k
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	u = float64(0)
	c = u
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193838
	f = Fn3478(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193841
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	p = H << 3
	e = *(*int32)(unsafe.Add(a, uint32(o+p)+16))
	if uint32(e+-2042) < 4721 {
		goto c
	}
	if uint32(e+-6765) < 456 {
		goto c
	}
	if uint32(e+-7223) < 4294961929 {
		goto c
	}
	if e&8190 == 1858 {
		goto c
	}
	if uint32(e+-1894) < 38 {
		goto c
	}
	if 105 < uint32(e+-1934) {
		q = f
		r = o
		s = p
		goto i
	}
c:
	j = Fn25607(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	q = j
	r = K
	s = J << 3
i:
	L = *(*int32)(unsafe.Add(a, uint32(r+s)+152))
	g = m.T0[L].(func(*base.Module, int32, int32) int32)(m, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193842
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		x = c
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto d
	}
	l = h
j:
	U = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 193837
	y = base.F64_add(v, U)
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if O < P {
		c = l
		v = y
		goto h
	}
	z = l
	A = y
	goto g
e:
	l = x
	goto j
d:
	if base.F64_ge(c, h) != 0 {
		goto k
	}
	w = h
l:
	x = w
	goto e
k:
	w = c
	goto l
}
func Fn13627(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, f, q, r, h, e, s, t, u, g, v, j, w int32
	var x, y, z, A, c, i, d, B, k, C, D, E, F, G, H int32
	var l int64
	var I, J, K, L, N, O, P, Q float64
	_ = C
	n = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 398401166376965
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	f = Fn22911(m, 83110224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn13628(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92763
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	if h == 0 {
		goto b
	}
	e = Fn3477(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92764
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92765
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(t < u) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92766
	g = Fn3478(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	j = 0
	if g == j {
		c = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-6267) {
		c = g
		goto c
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	d = Fn22911(m, 83104688)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92769
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if c == 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(c)+24))
	J = *(*float64)(unsafe.Add(a, uint32(c)+16))
	K = *(*float64)(unsafe.Add(a, uint32(c)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	L = *(*float64)(unsafe.Add(a, uint32(c)+32))
	N = *(*float64)(unsafe.Add(a, uint32(c)+40))
	O = *(*float64)(unsafe.Add(a, uint32(c)+48))
	P = *(*float64)(unsafe.Add(a, uint32(c)+56))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+64))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = Q
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = P
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = O
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92772
	if i == k {
		goto b
	}
	C = Fn3413(m, i, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 92765
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E < F {
		goto e
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 48
	return f
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13650(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32 {
	a := m.M
	var u, v, b, w, j, k, h, x, i, y, z int32
	var A, B, l, d, C, e, n, o, p, c, D, E, q, F, f, r float64
	var s, t, g, G, H float64
	u = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if base.F64_gt(l2, float64(0)) == u {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93117
	if l0 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93118
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	l = A
i:
	d = float64(1.7976931348623157e+308)
	C = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	e = base.F64_div(base.F64_sub(l, C), l2)
	if base.F64_ne(d, d) != 0 {
		o = d
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_div(float64(1), e), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	p = e
j:
	c = p
k:
	if base.F64_gt(l3, float64(0)) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93121
	if l0 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93122
	if l1 == 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	q = D
m:
	F = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	f = base.F64_div(base.F64_sub(q, F), l3)
	if base.F64_ne(c, c) != 0 {
		s = c
		goto e
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), f), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	t = f
n:
	g = t
o:
	if base.F64_eq(g, float64(1.7976931348623157e+308)) != 0 {
		i = 0
		goto f
	}
	if base.F64_le(g, float64(0)) != 0 {
		i = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93125
	h = Fn22911(m, 83102656)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93126
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if l1 == 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_add(base.F64_mul(l3, g), H)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_add(G, base.F64_mul(l2, g))
	i = h
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	m.G0 = b + 32
	return i
a:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_lt(l2, float64(0)) == 0 {
		c = float64(1.7976931348623157e+308)
		goto k
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93119
	if l0 == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93120
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 == 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = B
	goto i
d:
	p = o
	goto j
b:
	if base.F64_le(d, e) != 0 {
		goto p
	}
	n = e
q:
	o = n
	goto d
p:
	n = d
	goto q
l:
	if base.F64_lt(l3, float64(0)) == 0 {
		g = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93123
	if l0 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 93124
	if l1 == 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	q = E
	goto m
e:
	t = s
	goto n
c:
	if base.F64_le(c, f) != 0 {
		goto r
	}
	r = f
s:
	s = r
	goto e
r:
	r = c
	goto s
g:
	return 0
}
func Fn14175(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var k, l, b, n, d, o, p, g, c, q, i, r, s, t, u, v int32
	var w, x, y, e, z, A, B, C, j, D, f, E, F, G, H, I int32
	var J, K, L, h, N, O, P, Q, R int32
	var S, T float64
	_, _ = k, E
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182813
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	d = Fn22911(m, 82683728)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182814
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn4338(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182816
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	c = Fn4343(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182817
	if c == i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182818
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+108))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182822
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	e = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if 4294967293 < uint32(C+-7275) {
		f = e
		goto e
	}
	j = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = j
e:
	S = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ge(l1, S) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182826
	if d == 0 {
		goto b
	}
	E = Fn4344(m, d, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_le(l2, T) != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182818
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+108))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182819
	h = Fn22911(m, 82591976)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn1610(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182821
	Fn22925(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return d
}
func Fn14374(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var o, p, b, q, f, r, s, h, t, e, u, v, w, g, x, j int32
	var y, z, A, B, C, c, d, D, i, E, F, G, H, I, J, K int32
	var L, N int32
	var k int64
	var O, P, l, n float64
	_, _ = o, H
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 467700463697924
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	f = Fn22911(m, 82646704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108896
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn3419(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108897
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108898
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	h = Fn14421(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108900
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto b
	}
	e = Fn3477(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108901
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108902
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(v < w) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108903
	g = Fn3478(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108904
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	j = 0
	if g == j {
		c = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+16))
	if 4294967293 < uint32(A+-5567) {
		c = g
		goto c
	}
	B = Fn25607(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108905
	d = Fn22911(m, 83148528)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108906
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)+80))
	P = *(*float64)(unsafe.Add(a, uint32(c)+88))
	l = *(*float64)(unsafe.Add(a, uint32(c)+64))
	n = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(l2, n)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(l1, l)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(l2, base.F64_add(n, P))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(l1, base.F64_add(l, O))
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = base.I32_div_s(d-F, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108909
	if f == i {
		goto b
	}
	H = Fn3413(m, f, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 108902
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J < K {
		goto e
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return f
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, g, f, o, d, p, q, r, c, s, t, u, v int32
	var w, x, y, z, A, e, B, C, D, E, h, F, i, j, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U int32
	_, _ = G, P
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63931
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63932
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = 1
	f = Fn20803(m, l1, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63933
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	d = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63934
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn1721(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63936
	if f == 0 {
		goto b
	}
	c = Fn21029(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63937
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63938
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+108))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63939
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	e = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63941
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+16))
	if uint32(E+-1403) < 2 {
		i = e
		goto e
	}
	h = Fn25607(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63942
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	G = Fn1723(m, d, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 63938
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+108))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63943
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[102]))
	P = Fn1723(m, d, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 63944
	R = Fn1573(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return R
b:
	Fn22909(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	_ = d
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25961
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn22911(m, 83201928)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25962
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn15239(m, c, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25963
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25970
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
		i = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = i
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15238(m *base.Module) int32 {
	a := m.M
	var h, i, b, j, f, k, l, n, o, p, q, r, c, s, t, u int32
	var v, w, x, y, d, z, A, B, C, D, E, e, F, G, H, g int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 80210
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	f = *(*int32)(unsafe.Add(a, _consts[103]))
	if f&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = f | 1
	Fn15237(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80211
	l = Fn25522(m, 83185064)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn1569(m, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80212
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	q = Fn25510(m, 83183456)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80213
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = Fn15630(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	d = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80214
	z = Fn15626(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80215
	e = Fn22911(m, 83202184)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80216
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn15622(m, e, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = base.I32_div_s(c-J, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(I+K))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	L = Fn15626(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = base.I32_div_s(c-Q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(P+R))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80218
	S = Fn15631(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = base.I32_div_s(c-W, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(V+X))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 80219
	Y = Fn15228(m, b, c)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = aa
		m.G0 = b + 32
		return Y
	}
a:
	return 0
}
func Fn15240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, p, q, r, g, s, t, h, u, v, w int32
	var x, d, y, z, i, A, B, C, e, D, E, j, F, G, H, f int32
	var I, J, K, L, N, O, P int32
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 7170
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn22911(m, 83181680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7171
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	p = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if p&1 != 0 {
		goto b
	}
	Fn9366(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7172
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn5500(m, c, l2, g, r, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4627448617123184640
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 16
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(c-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7173
	d = Fn22911(m, 82646704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7174
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.I32_div_s(c-B, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(A+C))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7175
	e = Fn22911(m, 82646704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn3419(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = base.I32_div_s(c-G, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7177
	f = Fn22911(m, 82646704)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn3419(m, f)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[2]))
		N = *(*int32)(unsafe.Add(a, _consts[3]))
		O = base.I32_div_s(c-N, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(K)
		*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
		P = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = P
		m.G0 = b + 32
		return c
	}
a:
	return 0
}
func Fn15617(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, d, s, t, e, u, v, w, c, x, h, y, z int32
	var A, B, C, D, E, F, f, G, i, H, j, I, g, J, K, L int32
	var k, l, n, N, o, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _ = p, P
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 26037
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26040
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+224))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26041
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26042
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26043
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+104))
	f = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26046
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	j = H << 3
	I = *(*int32)(unsafe.Add(a, uint32(i+j)+16))
	if 4294967283 < uint32(I+-2231) {
		k = f
		l = i
		n = j
		goto e
	}
	g = Fn25607(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	k = g
	l = L
	n = K << 3
e:
	N = *(*int32)(unsafe.Add(a, uint32(l+n)+100))
	o = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26047
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	P = Fn1723(m, d, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26042
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<3)+108))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 26048
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = Fn1573(m, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Z
		m.G0 = b + 32
		return X
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15682(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, d, n, c, o, p, q, r, s, t, u, e, v int32
	var w, x, y, i, f, z, A, B, C, D, g, E, F, G, H, I int32
	var h, J, K, L int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99784
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	d = Fn15722(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99785
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn15722(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1911) < 2 {
		goto e
	}
d:
	if c == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if uint32(u+-1911) < 2 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99786
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = Fn22911(m, 82953912)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn10307(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99788
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99789
	Fn10308(m, e, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 99790
	Fn10308(m, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99792
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == i {
		goto b
	}
	Fn3599(m, f, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99798
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+112))
	m.T0[H].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99800
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	Fn3599(m, h, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99794
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+112))
	m.T0[C].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 99796
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == 0 {
		goto b
	}
	Fn3599(m, g, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15713(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, d, I int32
	var e, J, K, L, N, O, P, Q, R int32
	_, _, _ = o, x, G
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 681680029351939
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l0 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158717
	i = Fn21045(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158718
	Fn21047(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158719
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158720
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158721
	o = Fn1586(m, c, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158722
	q = Fn21045(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 63 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158723
	s = Fn21045(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158724
	Fn21047(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158725
	Fn21047(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158726
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	x = Fn1723(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158727
	z = Fn21045(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 63 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158728
	B = Fn21045(m, l0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 33 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158729
	Fn21047(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158730
	Fn21047(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158731
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	G = Fn1723(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 158732
	d = Fn22911(m, 83205264)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 158733
	e = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	J = Fn1573(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = base.I32_div_s(d-O, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return d
d:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, d, s, t, u, g, v, w, x, c int32
	var y, z, A, B, C, D, E, e, f, F, G, H, I, h, J, K int32
	var L, N, O, P, Q, R, S, i, T, j, U, V, W, X, Y int32
	var k int64
	_, _ = l, W
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 25834228285444
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn8988(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6016
	Fn8989(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6017
	Fn8987(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6018
	d = Fn22911(m, 83207424)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	t = Fn25522(m, 83207424)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = Fn1569(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6020
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	w = Fn25510(m, 83183456)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = Fn22907(m, w, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6021
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	z = Fn15630(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = base.I32_div_s(c-D, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(C+E))) = uint8(B)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6022
	f = Fn22911(m, 83202184)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	H = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn15624(m, f, 1, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	L = base.I32_div_s(c-K, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6024
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	N = Fn15631(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = base.I32_div_s(c-R, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6025
	i = Fn15228(m, g, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6026
	Fn9043(m, d, j, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6028
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	W = Fn3413(m, l1, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = Y
	m.G0 = b + 32
	return
}
func Fn16016(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, f, d, u, e, v, w, x, y, z, c int32
	var k, A, g, B, h, C, D, E, l, F, n, G, o, H, I, i int32
	var J, K, L, N int32
	var j int64
	_ = p
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 578446195425286
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = Fn16017(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134682
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	d = Fn15761(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 134683
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134684
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if e != 0 {
		goto e
	}
	c = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134685
	k = Fn13439(m, 12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	g = Fn22911(m, 83207752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134687
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = Fn22911(m, 83220096)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134688
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134690
	D = Fn1709(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = Fn1706(m, c, 1, D+-1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134691
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	Fn15820(m, h, l, k, 1, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134692
	Fn15758(m, g, h, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 48
	return g
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134693
	i = Fn22911(m, 82587408)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134694
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn1610(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 134695
	Fn22925(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1) < 2 {
		c = e
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto c
}
func Fn16047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, v, k, w, h, i, x, c, y, z, d, A, e, B int32
	var C, D, l, E, n, F, G, f, o, H, I, J, p, K, q, g int32
	var L, N, O, r, P, s, Q, R, j, S, T int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 122260
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == t {
		goto a
	}
	k = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+628))
	if 0 < w {
		j = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122262
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if h == 0 {
		goto a
	}
	i = Fn4071(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122264
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto a
	}
	c = Fn4085(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122265
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122266
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(z != 0) == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122268
	d = Fn4097(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122272
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if D&-2 == 4984 {
		n = e
		goto f
	}
	l = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	n = l
f:
	F = Fn5910(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122274
	if f == o {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<3)+16))
	if uint32(J+-5335) < 2 {
		q = f
		goto h
	}
	p = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122276
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(L+N<<3)+16))
	if uint32(O+-5351) < 2 {
		s = g
		goto i
	}
	r = Fn25607(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	s = r
i:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if Q == 0 {
		j = k
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 122266
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto e
	}
d:
	j = 0
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return j
a:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn16568(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, f, w, x, g, y, z, k, h, A, i, B, l int32
	var C, D, n, o, c, E, F, G, p, j, H, q, I, r, J, K int32
	var L, d, N, O, P, Q, R, S, T, e, U, V int32
	var s int64
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l0 == t {
		goto d
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126304
	f = Fn5741(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	if g == x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126311
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	p = g
f:
	j = Fn5061(m, p, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126313
	if j == q {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	r = Fn5020(m, j, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126314
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	K = Fn25522(m, 83246544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = Fn2007(m, K, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126315
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		e = 0
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+16))
	if Q&-2 == 616 {
		e = d
		goto b
	}
	R = Fn25607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	e = T
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126305
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	z = *(*int32)(unsafe.Add(a, _consts[116]))
	k = 0
	h = Fn5117(m, y, z, 1, 2, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126306
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = Fn5127(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126307
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	l = Fn5133(m, h, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126308
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	n = 0
	o = -1
	c = Fn5102(m, D, n, l, n, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn5103(m, h, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 126311
	if c == G {
		goto c
	}
	p = c
	goto f
}
func Fn16677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, q, r, d, s, t, u, v, f, w, g int32
	var x, h, i, j, k, y, z, A, B, C, D, E, F, G, e, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _, _ = l, z, B, E, J, L
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61668
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn22911(m, 82569200)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61669
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61670
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61671
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	r = *(*int32)(unsafe.Add(a, _consts[119]))
	d = Fn15667(m, l2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61673
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[120]))
	u = Fn1714(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61674
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	g = Fn15667(m, l2, w, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61675
	h = 89351808
	i = 89350960
	j = 61677
	k = 61676
d:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = Fn1723(m, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	B = Fn1723(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = Fn1723(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61681
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	e = Fn15667(m, l2, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61682
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	I = *(*int32)(unsafe.Add(a, _consts[121]))
	J = Fn1723(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61683
	L = Fn1723(m, c, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 61684
	O = Fn1573(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 32
		return O
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 61678
	h = 89351812
	i = 89350956
	j = 61680
	k = 61679
	goto d
}
func Fn16683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, b, u, v, f, w, c, x, y, k, z, A, g, d, B int32
	var l, n, h, o, p, e, C, D, E, i, F, G, H, q, I, j int32
	var J, K int32
	var r int64
	_ = G
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 257904196190212
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l3 == s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60049
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	f = Fn15667(m, l3, v, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60050
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = Fn22911(m, 82646704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60051
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn3419(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60052
	k = *(*int32)(unsafe.Add(a, _consts[123]))
	if k&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = k | 1
	Fn16648(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60054
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == A {
		goto b
	}
	d = Fn5063(m, g, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60055
	if d == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n < 1 {
		j = c
		goto c
	}
	h = (d + 15) & -4
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60056
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60057
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	e = Fn5754(m, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60059
	D = Fn1709(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60060
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60061
	i = Fn16599(m, l2, l1, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 60063
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if c == 0 {
		goto b
	}
	G = Fn3413(m, c, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	q = o + -1
	if q != 0 {
		h = h + 4
		o = q
		goto g
	}
	j = c
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = J
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	j = I
	goto c
a:
	return 0
}
func Fn16910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, q, b, r, s, t, u, v, w, c, x, h, y, z, i, A int32
	var d, B, f, C, g, D, j, E, k, F, l, G, n, o, H, I int32
	var J, K, L, N, O int32
	var p int64
	e = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 269595097169925
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 == e {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if u&-2 == 1436 {
		c = l1
		goto c
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62772
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn15667(m, l3, x, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62773
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	i = Fn15667(m, l3, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62774
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62775
	d = Fn16599(m, c, l2, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	f = Fn22911(m, 83433288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62778
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[126]))
	j = Fn17676(m, g, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62779
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	Fn20993(m, f, j, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62780
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	l = Fn20994(m, f, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 62781
	if d == n {
		goto b
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(d-I, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 62782
	K = Fn8460(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = N
		m.G0 = b + 48
		return K
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17066(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, c, w, l, x, y, n, o, f, z, g, A, B int32
	var h, i, C, j, D, d, E, F, G, k, H, I, J, e, K, p int32
	var L, N, O, q, r, P, Q, R, s, S, T int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149009
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	c = Fn22911(m, 82841664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149010
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = Fn17067(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149011
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn7837(m, c, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149013
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c == n {
		goto b
	}
	o = 2
	f = Fn7860(m, c, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149015
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn7838(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149016
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149018
	if h == 0 {
		goto b
	}
	i = Fn16991(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149020
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn15501(m, i, base.F64_convert_i32_s(B^-1))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149022
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+128))
	k = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		s = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149023
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	I = Fn25510(m, 83196568)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = Fn22907(m, I, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(e-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(p)
	q = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149024
	r = Fn3469(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149025
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Q = Fn15559(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return s
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17087(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, c, w, l, x, y, n, o, f, z, g, A, B int32
	var h, i, C, j, D, d, E, F, G, k, H, I, J, e, K, p int32
	var L, N, O, q, r, P, Q, R, s, S, T int32
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149256
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	c = Fn22911(m, 82841664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149257
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	l = Fn17088(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149258
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn7837(m, c, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149260
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if c == n {
		goto b
	}
	o = 2
	f = Fn7860(m, c, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	g = Fn7838(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149265
	if h == 0 {
		goto b
	}
	i = Fn16991(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149267
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	j = Fn15501(m, i, base.F64_convert_i32_s(B+1))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149269
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+136))
	k = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		s = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	I = Fn25510(m, 83196568)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = Fn22907(m, I, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = base.I32_div_s(e-N, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(L+O))) = uint8(p)
	q = (e + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149271
	r = Fn3469(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Q = Fn15557(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	m.G0 = b + 32
	return s
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17152(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, i, u, v, j, k, g, w, h, x, y int32
	var e, z, A, B, c, C, D, E, F, l, G, H, I, f, J, n int32
	var K, L, N, o, p, O, P, Q, R, S int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 148899
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = Fn22911(m, 82841664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148900
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn17153(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148901
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn7837(m, d, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148903
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto b
	}
	k = 2
	g = Fn7860(m, d, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148905
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn7838(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148908
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+128))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148909
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148910
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	l = m.T0[F].(func(*base.Module, int32, float64) int32)(m, c, base.F64_convert_i32_s(y^-1))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	H = Fn25510(m, 83196568)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = Fn22907(m, H, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = base.I32_div_s(f-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(n)
	o = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148912
	p = Fn3469(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 148913
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	P = Fn15559(m, p)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return P
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, d, v, w, x, y, j, z, g, A, k, e, B int32
	var f, C, D, E, h, F, G, l, n, o, p, i, H, I, q, r int32
	var J, K, L, N int32
	var c float64
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 639640889458691
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == s {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+100))
	m.T0[x].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 148929
	j = Fn17153(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	g = Fn7887(m, l1, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148933
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	k = 2
	e = Fn7860(m, g, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148935
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(C+D<<3)+128))
	h = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148937
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	c = Fn15477(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(c), float64(2.147483648e+09)) == 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148938
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if e == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148939
	i = Fn7838(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148940
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148941
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = Fn7812(m, l1, o+(I^-1), q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 148942
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Fn7844(m, e, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if base.F64_gt(c, float64(0)) != 0 {
		goto e
	}
	l = -2147483648
f:
	if base.F64_ne(c, c) != 0 {
		goto g
	}
	n = l
h:
	o = n
	goto d
e:
	l = 2147483647
	goto f
g:
	n = 0
	goto h
}
func Fn17175(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, i, u, v, j, k, g, w, h, x, y int32
	var e, z, A, B, c, C, D, E, F, l, G, H, I, f, J, n int32
	var K, L, N, o, p, O, P, Q, R, S int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149146
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = Fn22911(m, 82841664)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149147
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = Fn17176(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149148
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn7837(m, d, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149150
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == j {
		goto b
	}
	k = 2
	g = Fn7860(m, d, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149152
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto b
	}
	h = Fn7838(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149153
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149155
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+136))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149157
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+108))
	l = m.T0[F].(func(*base.Module, int32, float64) int32)(m, c, base.F64_convert_i32_s(y+1))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149158
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	H = Fn25510(m, 83196568)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = Fn22907(m, H, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = base.I32_div_s(f-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(n)
	o = (f + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149159
	p = Fn3469(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149160
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	P = Fn15557(m, p)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return P
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17209(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var k, s, b, t, h, d, u, v, w, x, c, y, z, A, B, C int32
	var D, E, F, G, e, H, I, J, K, l, L, n, f, N, o, O int32
	var P, Q, R, S, T, U, V int32
	var i, p, W, q, g, j, r float64
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 583703235395586
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h == k {
		goto b
	}
	d = Fn4076(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+224))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135907
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135908
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+108))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	r = float64(0)
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
d:
	i = float64(0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135909
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+104))
	e = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135910
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		g = float64(0)
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+16))
	if uint32(K+-6385) < 2 {
		n = e
		goto g
	}
	l = Fn25607(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l == 0 {
		g = float64(0)
		goto c
	}
	n = l
g:
	f = n
	p = float64(0)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135911
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	W = Fn16439(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135912
	q = base.F64_add(p, W)
	o = Fn16449(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o != 0 {
		f = o
		p = q
		goto h
	}
	g = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135908
	if base.F64_gt(g, i) != 0 {
		goto i
	}
	j = i
j:
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		i = j
		goto f
	}
	r = j
	goto e
i:
	j = g
	goto j
}
func Fn17283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, b, p, d, q, r, s, e, t, h, u, v, i, w, x int32
	var c, j, y, z, A, B, C, D, E, k, F, G, H, I, J, K int32
	var f, g, L, N, l, O, P, Q, R, S int32
	_, _ = B, D
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 648578716401667
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l1 == n {
		goto b
	}
	d = Fn3477(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151010
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151011
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(r < s) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151012
	e = Fn3478(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(h+u<<3)+16))
	if 4294967247 < uint32(v+-6457) {
		c = e
		j = h
		goto e
	}
	i = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	c = i
	j = x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151015
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(j+y<<3)+120))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151017
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto b
	}
	B = Fn3413(m, l2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	if l3 == 0 {
		goto b
	}
	D = Fn3413(m, l3, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(k+F<<3)+16))
	if uint32(G+-6443) < 4294967292 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 151020
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(k+H<<3)+16))
	if 4294967291 < uint32(I+-6443) {
		f = c
		goto g
	}
	J = Fn25607(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151021
	g = Fn22911(m, 82646704)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	Fn3419(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151023
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151024
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn17283(m, l0, l, g, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 151011
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P < Q {
		goto d
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn17720(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, c, o, p, q, r, f, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, e, F, G, H, g, I, h, J int32
	var i, K, L, N, O, P, d, Q, R int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43914
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	c = Fn17676(m, l0, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43915
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	p = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if p&1 != 0 {
		goto c
	}
	Fn19281(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43916
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == r {
		goto d
	}
	if c == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43917
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[130]))
	t = Fn1736(m, s, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43918
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	w = Fn1736(m, v, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43919
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	z = Fn1736(m, y, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43920
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	C = Fn2174(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[129]))
	d = E
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return d
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = *(*int32)(unsafe.Add(a, _consts[39]))
	d = P
	goto b
f:
	O = *(*int32)(unsafe.Add(a, _consts[39]))
	d = O
	goto b
g:
	N = *(*int32)(unsafe.Add(a, _consts[134]))
	d = N
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43921
	e = Fn22911(m, 82679816)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43922
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	G = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn4241(m, e, c, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 43923
	g = Fn22911(m, 83338352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43924
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn4244(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43925
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = Fn4244(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43926
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn19279(m, g, h, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = g
	goto b
}
func Fn17811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, f, n, o, p, q, r, s, t, g, u, v int32
	var w, d, x, y, z, A, B, C, D, E, h, F, G, H, I, J int32
	var K, i, L, N, O, P, c, Q, R int32
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 88979
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = f | 1
	Fn17803(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88980
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88981
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+100))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 3 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88982
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	d = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 88983
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+104))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if d == B {
		c = g
		goto a
	}
	if l1 == 0 {
		goto e
	}
	switch d + -43 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if d == 35 {
		goto i
	}
	if d == 126 {
		goto j
	}
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[136]))
	if d == 42 {
		goto k
	}
	h = D
l:
	c = h
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	m.G0 = b + 32
	return c
b:
	return 0
d:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	switch d + -43 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if d == 35 {
		goto p
	}
	if d == 126 {
		goto q
	}
n:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[136]))
	if d == 42 {
		goto r
	}
	i = J
s:
	c = i
	goto a
h:
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	c = I
	goto a
i:
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	c = H
	goto a
f:
	G = *(*int32)(unsafe.Add(a, _consts[139]))
	c = G
	goto a
j:
	F = *(*int32)(unsafe.Add(a, _consts[140]))
	c = F
	goto a
k:
	h = E
	goto l
o:
	P = *(*int32)(unsafe.Add(a, _consts[141]))
	c = P
	goto a
p:
	O = *(*int32)(unsafe.Add(a, _consts[142]))
	c = O
	goto a
m:
	N = *(*int32)(unsafe.Add(a, _consts[143]))
	c = N
	goto a
q:
	L = *(*int32)(unsafe.Add(a, _consts[144]))
	c = L
	goto a
r:
	i = K
	goto s
}
func Fn17892(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, r, b, s, g, i, f, t, j, k, u, l, n, v, w, d int32
	var o, x, y, h, z, c, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T int32
	var p, U, e float64
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199191993253890
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if g == q {
		goto d
	}
	f = Fn3826(m, g, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46379
	if f == j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+u<<3)+16))
	if uint32(l+-6899) < 4294964960 {
		goto e
	}
	if 2327 < uint32(l+-4565) {
		d = f
		o = k
		goto f
	}
e:
	n = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	d = n
	o = w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46380
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(o+x<<3)+144))
	h = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46381
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	c = Fn2179(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46382
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46383
	p = float64(3)
	B = *(*int32)(unsafe.Add(a, _consts[146]))
	C = Fn1736(m, c, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46384
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	F = Fn1736(m, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46385
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	I = Fn1736(m, c, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46386
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	L = Fn1736(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = float64(0)
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 46387
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P<<3)+104))
	U = m.T0[Q].(func(*base.Module, int32, float64) float64)(m, d, float64(0))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = U
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = T
	m.G0 = b + 32
	return e
c:
	e = float64(0)
	goto b
d:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn17900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, b, p, d, f, c, q, g, r, h, s, t, u, v, w int32
	var x, y, z, A, i, B, C, e, j, D, E, F, G, k, H, l int32
	var I, J, K, L, N, O int32
	var P, Q, R, S, T float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177490
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if l2 == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177492
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto b
	}
	c = Fn12079(m, f, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177493
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177494
	P = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(d)+16))
	g = Fn13684(m, P, Q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177496
	if g == 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = Fn13685(m, g, R)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177497
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177498
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+120))
	m.T0[v].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(d)+8))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177499
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+184))
	i = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177501
	T = Fn17122(m, l0, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 177502
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	j = Fn12063(m, base.F64_mul(base.F64_sub(S, T), float64(0.5)))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177503
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+192))
	k = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 177505
	if e == l {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+148))
	m.T0[K].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn18265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, f, s, k, t, e, u, v, c, w, d, x, g int32
	var y, l, z, A, B, C, D, i, j, E, F, n, G, H, I, J int32
	var K, L, h, N, O, P, Q, R, S, T int32
	var o int64
	_ = K
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199625784950789
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	f = Fn22911(m, 82661232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46480
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn3812(m, f, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46481
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = Fn22911(m, 83305064)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46483
	c = Fn22911(m, 83309960)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46484
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = Fn22911(m, 83300824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	g = Fn4163(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46487
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	l = 0
	if g == l {
		i = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+16))
	if uint32(B+-1) < 2 {
		i = g
		goto b
	}
	C = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
b:
	j = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	n = 2048
	G = base.I32_div_s(d-F, n)
	*(*uint8)(unsafe.Add(a, uint32(E+G))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46488
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -9223372034707292160
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = base.I32_div_s(c-I, n)
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = Fn3827(m, f, l1, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 46490
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	h = Fn22911(m, 83283184)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[2]))
		R = *(*int32)(unsafe.Add(a, _consts[3]))
		S = base.I32_div_s(h-R, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(Q+S))) = uint8(P)
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
		T = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = T
		m.G0 = b + 48
		return h
	}
a:
	return 0
}
func Fn18381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, e, c, r, s, t, u, v, w, d, x, f, g int32
	var k, y, l, z, A, B, C, D, h, E, i, n, F, G, H, I int32
	var J, j, K, L int32
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 393831321174019
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == o {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 91697
	r = *(*int32)(unsafe.Add(a, _consts[132]))
	s = Fn1736(m, r, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91698
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	v = Fn1736(m, u, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91699
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = Fn12367(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91701
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	k = Fn12367(m, l1, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91704
	if d == l {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(z+A<<3)+200))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = Fn12394(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91711
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto d
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91710
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91705
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = Fn22911(m, 82573472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91707
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		goto b
	}
	n = Fn18354(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91708
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	Fn1605(m, h, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 91709
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, b, u, i, v, c, w, d, x, j, y, e, z, k, A int32
	var f, B, C, D, l, g, E, n, o, F, h, G, p, q, H, I int32
	var J, K int32
	var r int64
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 728117215756293
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = i | 1
	Fn18475(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169529
	c = Fn22911(m, 83315728)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169530
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = Fn19066(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169532
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	j = Fn18271(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169533
	e = Fn19091(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169535
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = Fn18271(m, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169536
	f = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	B = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if B&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169538
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if f == D {
		goto b
	}
	g = Fn18232(m, f, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169540
	if g == n {
		goto b
	}
	o = Fn18001(m, g, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 169541
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169542
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn17680(m, l1, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169544
	if h == p {
		goto b
	}
	q = Fn18271(m, h, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 169545
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	Fn18520(m, c, j, k, q)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 48
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18711(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var h, n, b, o, p, q, r, s, t, u, e, v, i, w, x, y int32
	var z, f, A, B, C, D, E, F, G, j, H, k, I, g, J, K int32
	var L int32
	var N, O, d, l, c float64
	h = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189653
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l3 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189654
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	p = Fn12321(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189655
	e = Fn22911(m, 83102656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189656
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189657
	N = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	O = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = N
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189659
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	d = base.F64_div(base.F64_mul(l2, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == i {
		goto d
	}
	c = float64(0)
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = z
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 189660
	f = Fn22911(m, 83119808)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189661
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn13868(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(l0-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189662
	Fn13874(m, f, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189663
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn18710(m, j, float64(-19), float64(-7), c, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189664
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn18710(m, k, float64(-19), float64(7), c, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 189666
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		goto c
	}
	Fn13874(m, g, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		c = float64(1.5707963267948966)
		goto b
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		c = float64(3.141592653589793)
		goto b
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		c = float64(4.71238898038469)
		goto b
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	l = l2
f:
	c = l
	goto b
e:
	l = float64(0)
	goto f
}
func Fn19071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, v, w, x, c, y, e, f, z, k, g int32
	var A, B, l, d, C, h, n, D, E, F, i, G, o, p, q, H int32
	var I, J, K, L, N, O, P int32
	_ = r
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168869
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	j = Fn19072(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168870
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168871
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+192))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168872
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168874
	f = *(*int32)(unsafe.Add(a, uint32(e)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if f == z {
		goto a
	}
	g = Fn12308(m, f, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168881
	p = g
d:
	q = Fn12321(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168883
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(I+J<<3)+192))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = O
		m.G0 = b + 32
		return L
	}
b:
	return 0
a:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168875
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l2 == B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	d = Fn17681(m, l2, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168877
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168879
	n = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+100))
	i = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168881
	if i == o {
		goto a
	}
	p = i
	goto d
}
func Fn19533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, b, j, k, l, n, c, s, t, f, u, v, d, w, x int32
	var y, z, g, A, h, B, o, C, e, D, E, F, G, H, I, p int32
	var J, i, K, L, N int32
	_, _, _ = x, E, H
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28557
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if l1 == q {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28558
	if 1 < l2 {
		goto d
	}
	l = 8
e:
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	c = Fn22911(m, 82569200)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28559
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28560
	f = Fn1572(m, c, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28562
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	d = Fn1572(m, f, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28563
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28564
	x = Fn1626(m, d, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28565
	z = *(*int32)(unsafe.Add(a, _consts[156]))
	g = Fn1572(m, d, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28567
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	h = Fn1572(m, g, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28569
	if h == o {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	e = Fn1572(m, h, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28570
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28571
	E = Fn1626(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28572
	G = *(*int32)(unsafe.Add(a, _consts[157]))
	H = Fn1572(m, e, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 28573
	p = Fn1573(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28574
	i = Fn23465(m, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 28576
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto b
	}
	Fn22925(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	m.G0 = b + 32
	return
d:
	l = 2108
	goto e
a:
	return
}
func Fn19731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, n, b, o, f, p, q, r, s, t, u, d, v, w, c int32
	var x, y, z, e, A, B, C, D, h, E, i, j, F, G, H, I int32
	var g, J, K, L, N, O, P, Q, R, S int32
	_, _ = l, F
	k = l3
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15654
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = Fn22911(m, 82646704)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15655
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn3419(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15656
	d = Fn22911(m, 82648584)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15657
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3962(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15659
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto b
	}
	c = Fn3477(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15660
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15661
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(y < z) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15662
	e = Fn3478(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15664
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<3)+16))
	if 4294967293 < uint32(D+-6061) {
		i = e
		goto e
	}
	h = Fn25607(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15666
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	if d == 0 {
		goto b
	}
	F = Fn3472(m, d, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15661
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H < I {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15667
	g = Fn22911(m, 83380360)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 15669
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Fn19698(m, g, l1, K, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		P = *(*int32)(unsafe.Add(a, _consts[3]))
		Q = base.I32_div_s(l0-P, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(O+Q))) = uint8(N)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, r, b, s, k, t, c, l, f, g, d, u, v, w, x, y int32
	var z, e, A, B, C, D, n, o, p, q, h, i, E, F, G, H int32
	var I, J, K, L, N, O, P, Q int32
	_ = G
	j = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 683582699864067
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if l4 == j {
		goto b
	}
	k = (l4 + 15) & -4
	t = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if t < 1 {
		q = j
		goto d
	}
	c = k
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159160
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159162
	if g == 0 {
		goto b
	}
	d = Fn4067(m, g, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159163
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto f
	}
	e = 0
c:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = base.I32_div_s(l4-C, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(B+D))) = uint8(A)
	if e != 0 {
		goto g
	}
	n = f
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159159
	o = l + 1
	p = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o < p {
		c = c + 4
		l = o
		goto e
	}
	q = base.B2i32(0 < p)
d:
	if l1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159164
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = Fn22911(m, 83410952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159165
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn20472(m, i, l1, l2, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 159167
	if h == 0 {
		goto b
	}
	G = Fn4344(m, h, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
k:
	Fn22930(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<3)+16))
	if uint32(x+-1) < 2 {
		e = d
		goto c
	}
	y = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
	goto c
g:
	n = e
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159168
	if q == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	N = base.I32_div_s(l0-L, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I
	goto j
}
func Fn20595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, f, r, g, s, t, u, v, c, w int32
	var h, x, y, z, A, d, B, i, C, D, E, F, e, G, H, j int32
	var I, J, K, L, N, O, P int32
	var Q float64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 98466
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l1 == k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98467
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+184))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98468
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn20580(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98469
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+192))
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98470
	h = Fn20588(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+192))
	d = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98473
	i = Fn12063(m, float64(-5))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98475
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+192))
	e = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98476
	Q = Fn20586(m, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98477
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = Fn13825(m, Q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98479
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+120))
	m.T0[L].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = O
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn20804(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, b, t, j, u, v, c, w, k, x, l, y, d, e, z int32
	var A, B, C, n, D, f, g, E, F, h, G, H, o, I, J, K int32
	var p, L, N, O, i, P, Q, R, S, T, q, U, V int32
	_, _ = r, J
	r = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 192298570743811
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	u = Fn20806(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		q = l0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 44774
	c = Fn22911(m, 82646704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44775
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn3617(m, c, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44776
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if c == l {
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < 1 {
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44777
	e = Fn3618(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44779
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(A+B<<3)+16))
	if uint32(C+-1403) < 2 {
		f = e
		goto g
	}
	n = Fn25607(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	f = n
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44781
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	E = Fn1709(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44783
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto b
	}
	G = Fn1709(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = Fn19308(m, f, 1, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44785
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	J = Fn3621(m, c, d, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	p = d + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p < L {
		d = p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44786
	N = Fn20806(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 44787
	i = Fn22911(m, 83434128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = base.I32_div_s(i-S, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(R+T))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	q = i
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = U
	m.G0 = b + 32
	return q
b:
	Fn22909(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20882(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var D, E, b, F, e, G, H, s, t, k, l, I, u, v, n, h int32
	var o, J, K, L, w, N, O, p, P, Q, R, S int32
	var T, f, U, g, c, i, x, y, z, q, V, d, W, j, A, B float64
	var C, r float64
	D = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G == D {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180592
	if e == 0 {
		goto b
	}
	T = Fn20568(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = base.F64_ceil(T)
	if base.F64_lt(base.F64_abs(f), float64(2.147483648e+09)) == 0 {
		goto i
	}
	k = base.I32_trunc_sat_f64_s(f)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180594
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	U = Fn20569(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = base.F64_floor(U)
	if base.F64_lt(base.F64_abs(g), float64(2.147483648e+09)) == 0 {
		goto k
	}
	n = base.I32_trunc_sat_f64_s(g)
l:
	if n < k {
		r = float64(0)
		goto e
	}
	h = k
	c = float64(0)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180595
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	if o == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = base.I32_rem_s(h, J)
	if K != 0 {
		q = c
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180596
	i = Fn20883(m, l0, l1, base.F64_convert_i32_s(h))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if base.F64_ne(c, c) != 0 {
		y = c
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto c
	}
	z = i
o:
	q = z
n:
	w = h + 1
	if w <= n {
		h = w
		c = q
		goto m
	}
	r = q
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 32
	return base.F64_add(r, float64(5))
b:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180598
	if e == 0 {
		goto b
	}
	V = Fn20568(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180599
	d = Fn20883(m, l0, l1, V)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 180601
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	if p == 0 {
		goto b
	}
	W = Fn20569(m, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 180602
	j = Fn20883(m, l0, l1, W)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		B = d
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto d
	}
	C = j
p:
	r = C
	goto e
i:
	if base.F64_gt(f, float64(0)) != 0 {
		goto q
	}
	s = -2147483648
r:
	if base.F64_ne(f, f) != 0 {
		goto s
	}
	t = s
t:
	k = t
	goto j
a:
	return float64(0)
q:
	s = 2147483647
	goto r
s:
	t = 0
	goto t
k:
	if base.F64_gt(g, float64(0)) != 0 {
		goto u
	}
	u = -2147483648
v:
	if base.F64_ne(g, g) != 0 {
		goto w
	}
	v = u
x:
	n = v
	goto l
u:
	u = 2147483647
	goto v
w:
	v = 0
	goto x
f:
	z = y
	goto o
c:
	if base.F64_ge(c, i) != 0 {
		goto y
	}
	x = i
z:
	y = x
	goto f
y:
	x = c
	goto z
g:
	C = B
	goto p
d:
	if base.F64_ge(d, j) != 0 {
		goto A
	}
	A = j
B:
	B = A
	goto g
A:
	A = d
	goto B
}
func Fn21347(m *base.Module) {
	a := m.M
	var p, r, b, s, d, t, u, v, f, w, x, c, y, z, g, h int32
	var A, e, B, i, j, C, q, D, k, l, E, F, n, o, G, H int32
	var I, J int32
	p = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 347239515947010
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<3)+72))
	f = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80849
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80850
	c = Fn22907(m, 82492552, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80851
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == z {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80852
	if h < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= h {
		goto a
	}
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80853
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == B {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80854
	if j < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C <= j {
		goto a
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(e+j<<(uint(q)%32)))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80855
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k == D {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80856
	if l < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80857
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == F {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 80858
	if o < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(G <= o) {
		*(*int32)(unsafe.Add(a, uint32(e+o<<2))) = 4
		H = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return
	}
a:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn21425(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, c, w, x, d, y, z, A, e, f, B, g, h int32
	var C, i, j, D, k, l, E, n, o, F, p, q, G, r, s, H int32
	var I, J int32
	_ = t
	t = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 191201
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	c = Fn22911(m, 83467320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191202
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn21424(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191204
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if c == 0 {
		goto c
	}
	Fn21562(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191205
	z = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if z&1 != 0 {
		goto d
	}
	Fn21711(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191206
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn21749(m, c, f, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191207
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	Fn21749(m, c, h, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191208
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	Fn21749(m, c, j, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191209
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	Fn21749(m, c, l, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191210
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	Fn21749(m, c, o, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191211
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	Fn21749(m, c, q, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 191212
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	s = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	Fn21749(m, c, s, r)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = I
		m.G0 = b + 32
		return c
	}
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21449(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, A, b, k, l, n, h, o, p, q, B, C, D, E, r, s int32
	var d, c, g, e, F, G, H, t, I, u, J, K, L, N, v, w int32
	var x, i, y, z, O, j, P, Q, R, S int32
	var T int64
	_ = B
	f = 0
	A = m.G0
	b = A - 208
	m.G0 = b
	k = b + 188
	l = b + 192
	n = -1
	h = f
	o = f
	p = f
	q = f
d:
	if n == 1 {
		d = h
		c = o
		g = p
		e = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 87167
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	Fn1612(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 8
	r = b + 8
	s = b + 4
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	d = b + 180
	c = k
	g = 0
	e = l
e:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 87168
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 208
	return l0
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto h
b:
	goto i
a:
	N = int32(m.ExcTag)
	T = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(H)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if g != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	I = 0
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 87169
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn1614(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 87170
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn22925(m, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	Fn95(m, t, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	v = int32(T)
	m.G0 = b
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+w)))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	y = b + w
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == y {
		goto m
	}
	j = 0
n:
	if j != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(b)+204))
		Q = *(*int32)(unsafe.Add(a, uint32(b)+200))
		R = *(*int32)(unsafe.Add(a, uint32(b)+196))
		n = j
		h = R
		o = Q
		p = x
		q = P
		goto d
	}
	Fn95(m, i, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = z
	goto n
}
func Fn21513(m *base.Module) {
	a := m.M
	var x, y, b, z, c, A, B, n, d, C, e, f, o, p, D, q int32
	var g, E, r, F, s, h, G, i, j, t, u, H, v, k, I, J int32
	var K, w, L, l, N, O, P, Q, R int32
	x = 0
	y = m.G0
	b = y - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 56531
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	c = Fn22907(m, 82491784, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+96))) = 244813135928
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 236223201334
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 227633266740
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 219043332146
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 210453397552
	B = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = B - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 64
	if n < 1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 13) & -2
	f = C
	o = n
c:
	p = f + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	q = o + -1
	if q != 0 {
		e = e + 2
		f = p
		o = q
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[172])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 56532
	g = Fn22907(m, 82491528, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 438086664293
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 429496729699
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 420906795105
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 244813135928
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 236223201334
	r = 16
	*(*int64)(unsafe.Add(a, uint32(b+r))) = 227633266740
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 219043332146
	*(*int64)(unsafe.Add(a, uint32(b))) = 210453397552
	F = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = F - r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	if s < 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = g + 12
	j = G
	t = s
e:
	u = j + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
	v = t + -1
	if v != 0 {
		i = i + 1
		j = u
		t = v
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, _consts[173])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 56533
	k = Fn22911(m, 82618504)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 56534
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	J = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if J&1 != 0 {
		goto f
	}
	Fn4157(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 56535
	w = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	Fn2804(m, k, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = k
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(l)
	*(*int32)(unsafe.Add(a, _consts[177])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 56536
	N = Fn25510(m, 82491528)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn22907(m, N, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		*(*int32)(unsafe.Add(a, _consts[178])) = P
		R = *(*int32)(unsafe.Add(a, uint32(b)+104))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 128
		return
	}
a:
	return
}
func Fn21657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, u, b, v, h, c, w, l, d, e, x, f, n, y, z, g int32
	var o, A, B, p, C, D, q, r, i, s, t, j, E, F, G, H int32
	var I int32
	k = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90344
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn22907(m, 82491784, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h < 1 {
		t = k
		goto d
	}
	l = 0
	d = l
	e = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90346
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x <= e {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12+e))))
	if uint32(f) < 32 {
		i = d
		goto e
	}
	if -1 < base.I32_extend8_s(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90347
	n = *(*int32)(unsafe.Add(a, _consts[179]))
	if n&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = n | 1
	Fn21651(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90348
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90349
	o = f + -128
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A <= o {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32((g+13)&-2+o<<1))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90350
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	if c == p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90351
	if d < 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < C {
		q = B
		goto f
	}
b:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 90354
	j = Fn22911(m, 82575928)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90355
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	Fn1587(m, j, c, 0, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return j
j:
	t = i
	goto d
e:
	s = e + 1
	if h != s {
		d = i
		e = s
		goto g
	}
	goto j
f:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32((c+13)&-2+d<<(uint(r)%32)))) = uint16(q)
	i = d + r
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90352
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 90353
	if d < 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= d {
		goto b
	}
	q = f
	goto f
}
func Fn21773(m *base.Module) {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, r, s, e, t, u, v int32
	var f, w, x, y, g, z, A, B, h, C, D, E, i, F, G, H int32
	var I, J int32
	_, _ = j, I
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91589
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = Fn22911(m, 83464920)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91590
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	o = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn21703(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91591
	d = Fn22911(m, 83464920)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91592
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn21703(m, d, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91593
	e = Fn22911(m, 83464920)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91594
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn21703(m, e, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91595
	f = Fn22911(m, 83464920)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91596
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	x = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn21703(m, f, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91597
	g = Fn22911(m, 83464920)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91598
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	A = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn21703(m, g, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91599
	h = Fn22911(m, 83464920)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	D = *(*int32)(unsafe.Add(a, _consts[191]))
	Fn21703(m, h, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 91601
	i = Fn22911(m, 83464920)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 91602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	G = *(*int32)(unsafe.Add(a, _consts[193]))
	Fn21703(m, i, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = 0
		*(*int32)(unsafe.Add(a, _consts[194])) = i
		J = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, l, p, n, u, v, w, x, i, y, c, h, e, j, z int32
	var q, o, A, B, k, C, D, E, F, f, d, g, r, s, G, H int32
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l < l1 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = base.I32_div_s(l0-w, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(v+x))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208025
	if l2 == n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208026
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	i = Fn1709(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 1 <= i {
		goto h
	}
	s = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	m.G0 = b + 32
	return
e:
	p = l1
	goto f
g:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = 0
	h = 2
	e = 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208027
	j = Fn1702(m, l2, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 113 < j {
		goto k
	}
	if j == 99 {
		goto l
	}
	if j != 108 {
		f = c
		d = h
		g = e
		goto a
	}
	q = 0
	f = c
	d = q
	g = q
a:
	r = f + 1
	if r < i {
		c = r
		h = d
		e = g
		goto j
	}
	s = d
	goto i
b:
	return
c:
	o = c + 1
	if o < i {
		goto m
	}
	f = o
	d = h
	g = e
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	goto c
o:
	f = c
	d = 1
	g = 0
	goto a
l:
	f = c
	d = 2
	g = 0
	goto a
k:
	if j == 114 {
		goto o
	}
	if j != 124 {
		f = c
		d = h
		g = e
		goto a
	}
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208028
	A = Fn1702(m, l2, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 124 {
		f = c
		d = h
		g = e
		goto a
	}
	k = c + 2
p:
	if e == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C + 1
r:
	if i == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208028
	E = Fn1702(m, l2, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 124 {
		k = k + 1
		goto p
	}
	f = k + -1
	d = h
	g = e
	goto a
d:
	f = i
	d = h
	g = e
	goto a
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D + 1
	goto r
	goto d
}
func Fn22389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, c, r, s, d, t, u, v, h, i, w int32
	var x, y, j, e, z, A, B, k, C, f, D, E, F, G, H, I int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849845178859524
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197871
	c = Fn22911(m, 83473616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197873
	d = Fn22911(m, 83499360)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197875
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197877
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = 0
	Fn22536(m, d, u, h, c, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197878
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < j {
		goto e
	}
	if j == 0 {
		k = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197880
	e = Fn22911(m, 83489288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197881
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22219(m, e, A, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return k
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 197882
	f = Fn22911(m, 83492960)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197883
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	Fn1605(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197884
	Fn22925(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, c, r, s, d, t, u, v, h, i, w int32
	var x, y, j, e, z, A, B, k, C, f, D, E, F, G, H, I int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849909603368964
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197886
	c = Fn22911(m, 83473616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197887
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197888
	d = Fn22911(m, 83499360)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197889
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197890
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197891
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197892
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = 0
	Fn22536(m, d, u, h, c, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197894
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < j {
		goto e
	}
	if j == 0 {
		k = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197895
	e = Fn22911(m, 83489288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197896
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22219(m, e, A, c, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return k
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 197897
	f = Fn22911(m, 83492960)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197898
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	Fn1605(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197899
	Fn22925(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, g, q, c, r, s, d, t, u, v, h, i, w int32
	var x, y, j, e, z, A, B, k, C, f, D, E, F, G, H, I int32
	var l int64
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 849974027878404
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197901
	c = Fn22911(m, 83473616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn21882(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197903
	d = Fn22911(m, 83499360)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197904
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197905
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if l1 == 0 {
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197906
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v <= 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197907
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = 0
	Fn22536(m, d, u, h, c, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn22537(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn21886(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < j {
		goto e
	}
	if j == 0 {
		k = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197910
	e = Fn22911(m, 83489288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197911
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+50)))
	Fn22219(m, e, A, c, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return k
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 197912
	f = Fn22911(m, 83492960)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197913
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	Fn1605(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 197914
	Fn22925(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, e, w, x, y int32
	var d, z, A, i, B, C, j, D, E, F, G, f, H, k, I, J int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853779368902660
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198787
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198788
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[197]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198789
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198790
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198791
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198792
	Fn22522(m, c, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198793
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198794
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	A = *(*int32)(unsafe.Add(a, _consts[198]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198795
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[198]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198796
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, d, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198797
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198798
	Fn22522(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198799
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198800
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, e, w, x, y int32
	var d, z, A, i, B, C, j, D, E, F, G, f, H, k, I, J int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 853903922954244
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198816
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198817
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[199]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198818
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198819
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198820
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198821
	Fn22522(m, c, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198823
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	A = *(*int32)(unsafe.Add(a, _consts[198]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198824
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[198]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198825
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, d, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198826
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198827
	Fn22522(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198828
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, e, w, x, y int32
	var d, z, A, i, B, C, j, D, E, F, G, f, H, k, I, J int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854028477005828
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198845
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198846
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[200]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198847
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198848
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198849
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198850
	Fn22522(m, c, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198851
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198852
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	A = *(*int32)(unsafe.Add(a, _consts[198]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198853
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[198]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198854
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, d, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198855
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198856
	Fn22522(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198857
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198858
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, g, r, c, s, t, h, u, v, e, w, x, y int32
	var d, z, A, i, B, C, j, D, E, F, G, f, H, k, I, J int32
	var l int64
	var n float32
	_ = o
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 854153031057412
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, _consts[195]))
	if g&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = g | 1
	Fn22516(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198874
	c = Fn22911(m, 83493472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198875
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	t = *(*int32)(unsafe.Add(a, _consts[201]))
	h = Fn22523(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn22288(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198877
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198878
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	n = float32(0)
	Fn22236(m, e, 0, float32(-0.095), n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198879
	Fn22522(m, c, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198880
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Fn22911(m, 83499616)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198881
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	A = *(*int32)(unsafe.Add(a, _consts[198]))
	i = Fn22523(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198882
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	C = *(*int32)(unsafe.Add(a, _consts[198]))
	j = Fn22523(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198883
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn22552(m, d, i, j, 5, float32(5.2), 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198884
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22522(m, c, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198885
	Fn22522(m, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198886
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = Fn22911(m, 83498336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 198887
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	k = 3
	Fn22541(m, f, k, k, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = J
		m.G0 = b + 32
		return f
	}
a:
	return 0
}
func Fn22498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, i, q, r, e, s, d, t, c, u, v, f, w int32
	var x, y, z, g, A, B, C, D, E, h, F, j, G, H, I int32
	var k, l float32
	_ = n
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199256
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	i = *(*int32)(unsafe.Add(a, _consts[195]))
	if i&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = i | 1
	Fn22516(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199257
	r = *(*int32)(unsafe.Add(a, _consts[202]))
	e = Fn22523(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199259
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	d = Fn21890(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199261
	c = Fn22911(m, 83493472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn22288(m, c, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199263
	f = Fn22911(m, 83490080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199264
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	k = float32(0)
	Fn22236(m, f, 5, float32(-6), k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199265
	Fn22522(m, c, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199266
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22522(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199267
	g = Fn22911(m, 83490080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199268
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	l = float32(0)
	Fn22236(m, g, 5, float32(-6), l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199269
	Fn22522(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22522(m, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 199271
	h = Fn22911(m, 83498336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 199272
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	j = 1
	Fn22541(m, h, j, j, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return h
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23090(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, v, c, w, x, h, y, z, A, B, C, D, E int32
	var F, g, G, d, H, i, e, f, j, k, I, J, K, l, L, N int32
	var n, O, P, Q, o, p, q, r, R, S, T int32
	_ = L
	s = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14978
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, _consts[203]))
	c = Fn22908(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[203]))
	if h == x {
		goto c
	}
	base.MemoryFill(m, c, int32(0), h)
c:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(83516632-z) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14980
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	A = Fn1707(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = base.I32_div_s(c-E, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(D+F))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 14982
	g = Fn22929(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14983
	d = Fn22907(m, 82492552, g<<1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g < 1 {
		goto e
	}
	i = 0
	e = i
	f = (d + 15) & -4
	j = g
	k = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14984
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	I = Fn22929(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14985
	if e == -2147483648 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K <= e {
		goto b
	}
	l = I + k
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14986
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 65047279697920
	n = Fn22929(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14987
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q <= e+1 {
		goto b
	}
	o = 2
	p = base.I32_div_s(n, o)
	if n&1 != 0 {
		goto g
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = q
	r = j + -1
	if r != 0 {
		e = e + o
		f = f + 8
		j = r
		k = l
		goto f
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[0])) = R
	m.G0 = b + 48
	return d
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 0 - p
	goto h
}
func Fn23498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, b, o, f, p, c, q, r, s, d, e, t, u, g, h int32
	var v, w, x, y, i, z, A, B, C, j, D, k, E, F, G, H int32
	var I, J int64
	_, _, _, _, _ = l, t, w, A, E
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 29928
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	f = *(*int32)(unsafe.Add(a, _consts[204]))
	if f&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = f | 1
	Fn23481(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29929
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s < 1 {
		goto d
	}
	d = (l1 + 15) & -4
	e = 0
e:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29932
	t = Fn1723(m, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29933
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29934
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = Fn24344(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29935
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	w = Fn1723(m, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn24246(m, I)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	i = e + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < z {
		d = d + 4
		e = i
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 29937
	A = Fn1723(m, c, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	J = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29938
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29939
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	Fn23673(m, l0, J)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29940
	j = Fn1573(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29941
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	E = Fn24610(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29942
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if k != 0 {
		goto g
	}
b:
	Fn22909(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return
}
func Fn23750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, r, s, t, d, g, u, f, v, w, e int32
	var x, y, z, A, B, C, D, E, h, F, G, H, I, J, i, j int32
	var K, L, k, N, l, O, P, Q, R, S int32
	_, _, _, _, _ = n, y, A, G, I
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33223
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn1584(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33226
	s = Fn1709(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 1 {
		goto e
	}
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33227
	g = Fn1702(m, l1, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 37 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33228
	f = d + 1
	v = Fn1709(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33229
	e = Fn1702(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 90 {
		goto b
	}
	if e == 102 {
		goto g
	}
	if e == 122 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33230
	y = Fn1586(m, c, 37)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33231
	A = Fn1586(m, c, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	i = f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33226
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = i + 1
	K = Fn1709(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j < K {
		d = j
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33236
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 33237
	l = Fn23741(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33238
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	P = Fn24674(m, k, l)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = R
		m.G0 = b + 32
		return P
	}
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33235
	I = Fn1586(m, c, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = d
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33233
	C = *(*int32)(unsafe.Add(a, _consts[205]))
	D = Fn23738(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = Fn23746(m, base.I64_extend_i32_s(D), 6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 33234
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	G = Fn1723(m, c, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, s, b, t, f, k, u, l, d, v, w, x, e, y, z, A int32
	var B, C, D, n, E, g, F, o, G, H, p, I, J, q, c, K int32
	var L, N, O, P, Q, R int32
	var h, i, r int64
	_, _, _ = z, C, I
	j = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37384
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37385
	if l2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37386
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	l = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	d = Fn22911(m, 82569200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37387
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Fn1584(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37388
	x = *(*int32)(unsafe.Add(a, _consts[207]))
	e = Fn1572(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37389
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37390
	z = Fn1626(m, e, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37391
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	C = Fn1572(m, e, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37392
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = Fn1573(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37393
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	g = Fn24163(m, l, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37395
	if g == o {
		goto b
	}
	Fn22925(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37396
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 37397
	H = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 83975200571393
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	if p == H {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 19553
	I = 0
	J = m.G0
	q = 16
	c = J - q
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 3264175144960
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	h = Fn25633(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	m.G0 = c + q
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 37399
	i = 1000
	r = base.I64_div_s(h, i)
	O = Fn23760(m, f, r-base.I64_extend_i32_u(base.B2i32(i^h < 0)&base.B2i32(r*i != h)))
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[0])) = Q
		m.G0 = b + 48
		return O
	}
a:
	return 0
}
func Fn23803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, b, p, f, i, q, j, c, r, s, t, d, u, v, w int32
	var x, y, z, k, A, g, B, l, C, n, e, D, E, F, G, H int32
	var I, J int32
	var K int64
	_, _ = v, y
	h = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37421
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37422
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37423
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	j = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	c = Fn22911(m, 82569200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37424
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37425
	t = *(*int32)(unsafe.Add(a, _consts[208]))
	d = Fn1572(m, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37426
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37427
	v = Fn1626(m, d, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37428
	x = *(*int32)(unsafe.Add(a, _consts[157]))
	y = Fn1572(m, d, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37429
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = Fn1573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37430
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	g = Fn24163(m, j, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37432
	if g == l {
		goto b
	}
	Fn22925(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22930(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37433
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	n = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37434
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	e = Fn23762(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37435
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37436
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E <= 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32((e+19)&-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 37437
	F = Fn23760(m, f, K)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[0])) = H
		m.G0 = b + 32
		return F
	}
a:
	return 0
}
func Fn24154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, v, f, c, d, w, x, y, z, A int32
	var B, e, h, i, j, C, D, k, g, E, F, l, G, n, H, I int32
	var J, K int32
	var o int64
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 171227461189636
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	if s&1 != 0 {
		goto d
	}
	Fn24110(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39868
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	Fn24093(m, l2, 1, 2, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39869
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39870
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f <= 0 {
		goto c
	}
	c = (l2 + 15) & -4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39871
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if 4294967293 < uint32(y+-2531) {
		e = d
		h = f
		goto f
	}
	z = Fn25607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = z
	h = B
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39872
	if h <= 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39873
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39874
	j = Fn24117(m, e, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		n = j
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D < 3 {
		k = 89449392
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39875
	k = c + 8
h:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39876
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39877
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn23669(m, l1, 128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 39878
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F <= 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39879
	Fn24127(m, e, l, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = g
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = H
	m.G0 = b + 32
	return n
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39872
	if f == 1 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 39873
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	goto b
}
func Fn24220(m *base.Module) {
	a := m.M
	var j, k, b, l, e, n, o, p, q, r, c, s, d, f, g, t int32
	var h, u, v, w, x, y, z, A, i, B, C, D int32
	_, _ = j, B
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30251
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = Fn22911(m, 83690072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn24389(m, e, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[211])) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30253
	q = Fn25510(m, 83690072)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	f = (c + 15) & -4
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30254
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	g = Fn22911(m, 83690072)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30255
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = Fn1744(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn24389(m, g, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30257
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w <= d {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = base.I32_div_s(c-z, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(y+A))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	i = d + 1
	if i != 128 {
		d = i
		f = f + 4
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[212])) = c
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 129196911230976
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, _consts[213]))
	if c&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[213])) = c | 1
	Fn24220(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	m.G0 = b + 16
	return
b:
	return
}
func Fn24463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, b, B, f, g, j, n, o, p, h, e, i, C, q, D int32
	var k, r, E, F, s, t, c, d, u, v, G, H, w, I, J, x int32
	var K, l, L, N, O, P int32
	var y int64
	_ = z
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if 200 < l3 {
		goto e
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31053
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31054
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31055
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < g {
		goto f
	}
	j = g
g:
	if j < 1 {
		goto h
	}
	n = l3 + 1
	o = 15
	p = -4
	h = 0
	e = (l1 + o) & p
	i = (l2 + o) & p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31057
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C <= h {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31058
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D <= h {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == k {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31059
	E = Fn24188(m, r, k, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
j:
	s = 4
	t = h + 1
	if j != t {
		h = t
		e = e + s
		i = i + s
		goto i
	}
h:
	c = base.B2i32(g < f) - base.B2i32(f < g)
	switch l0 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
	d = int32(uint32(c^-1) >> 31)
b:
	w = d
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[0])) = I
	m.G0 = b + 32
	return w
r:
	Fn22925(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22930(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31061
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	x = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	K = *(*int32)(unsafe.Add(a, _consts[215]))
	l = Fn24163(m, x, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31063
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l != 0 {
		goto r
	}
	goto c
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31060
	G = Fn24462(m, l0, u, v, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = G
	goto q
f:
	j = f
	goto g
a:
	return 0
l:
	d = base.B2i32(c == 0)
	goto b
p:
	d = base.B2i32(0 < c)
	goto b
o:
	d = base.B2i32(c < 1)
	goto b
n:
	d = int32(uint32(c) >> 31)
	goto b
m:
	d = base.B2i32(c != 0)
	goto b
}
func Fn24537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, q, h, r, s, c, i, j, t, u, k, v, d, l int32
	var e, w, x, y, z, A, B, f, C, D, E, F, G, H, g, I int32
	var J, n, K, L, N, O, P, Q, R, S int32
	_ = K
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24191
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l0 == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24192
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	h = l2 + l1
	r = Fn1709(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < h {
		goto d
	}
	if l2 < 1 {
		n = 0
		goto c
	}
	c = l1
	i = l2
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24199
	t = Fn1702(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = Fn1921(m, t, 16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if k < 0 {
		goto f
	}
	d = k + j<<4
	l = i + -1
	if l != 0 {
		c = c + 1
		i = l
		j = d
		goto e
	}
	if uint32(d) <= 1114111 {
		n = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24194
	e = Fn22911(m, 83700952)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24196
	x = *(*int32)(unsafe.Add(a, _consts[216]))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Fn24404(m, e, x, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24197
	Fn22925(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24206
	O = *(*int32)(unsafe.Add(a, _consts[217]))
	P = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Fn24404(m, g, O, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24207
	Fn22925(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24193
	K = Fn24295(m, l3, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[0])) = N
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24204
	g = Fn22911(m, 83700952)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if l4 != 0 {
		goto g
	}
	goto b
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24200
	f = Fn22911(m, 83700952)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24201
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24202
	D = *(*int32)(unsafe.Add(a, _consts[218]))
	E = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	Fn24404(m, f, D, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24203
	Fn22925(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
