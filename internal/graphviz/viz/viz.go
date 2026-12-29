package viz

import (
	_ "embed"
	"math"
	"math/bits"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"unsafe"
)

type AImports interface {
	A(m *Module, l0 int32, l1 int32, l2 int32, l3 int32)
	B(m *Module, l0 int32, l1 int32, l2 int32)
	C(m *Module) float64
	D(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	E(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	F(m *Module, l0 int32) int32
	G(m *Module, l0 int32, l1 int32, l2 int32) int32
	H(m *Module, l0 int32)
	I(m *Module)
	J(m *Module, l0 int32, l1 int32, l2 int32) int32
	K(m *Module, l0 int32) int32
	L(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	M(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32
	N(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
	O(m *Module, l0 int32) int32
	P(m *Module, l0 int64, l1 int32)
	Q(m *Module, l0 int32, l1 int32, l2 int32, l3 int32)
	R(m *Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
	S(m *Module, l0 int32, l1 int32) int32
	T(m *Module, l0 int32, l1 int32) int32
	U(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	V(m *Module, l0 int32, l1 int32) int32
	W(m *Module, l0 int32, l1 int32) int32
	X(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
}
type Module struct {
	memory      []byte
	maxMem      uint64
	M           unsafe.Pointer
	t0          []any
	g0          int32
	a           AImports
	memMu       *sync.Mutex
	memSize     *atomic.Uint64
	dataEnd     uint32
	memShared   bool
	threads     *threadPool
	threadStart func(*Module, int32, int32)
	memReserve  []byte
}

func New(a AImports) *Module {
	m := &Module{a: a}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = 2147483648
	m.memory = initLinearMemory(m, uint64(17039360), uint64(21299200))
	m.memSize.Store(17039360)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 846)
	m.g0 = int32(251728)
	initElem0_0(m)
	initElem0_1(m)
	initElem0_2(m)
	initElem0_3(m)
	m.dataEnd = 175016
	initData_0(m)
	return m
}

const InitialMemoryBytes = 17039360

func NewWithMemory(a AImports, memory []byte, memSize uint64) *Module {
	m := &Module{a: a}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = uint64(len(memory))
	m.memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.memory = adoptCallerMemory(m, memory, memSize, false)
	m.memSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 846)
	m.g0 = int32(251728)
	initElem0_0(m)
	initElem0_1(m)
	initElem0_2(m)
	initElem0_3(m)
	m.dataEnd = 175016
	return m
}
func NewFromSnapshot(a AImports, memory []byte, memSize uint64, globals []uint64) *Module {
	m := &Module{a: a}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = uint64(len(memory))
	m.memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.memory = adoptCallerMemory(m, memory, memSize, false)
	m.memSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 846)
	m.g0 = int32(251728)
	initElem0_0(m)
	initElem0_1(m)
	initElem0_2(m)
	initElem0_3(m)
	m.dataEnd = 175016
	restoreGlobals(m, globals)
	return m
}
func initElem0_0(m *Module) {
	m.t0[1] = fn2329
	m.t0[2] = fn2230
	m.t0[3] = fn2214
	m.t0[4] = fn2199
	m.t0[5] = fn2195
	m.t0[6] = fn2186
	m.t0[7] = fn2182
	m.t0[8] = fn2176
	m.t0[9] = fn2171
	m.t0[10] = fn24
	m.t0[11] = fn2166
	m.t0[12] = fn2018
	m.t0[13] = fn2017
	m.t0[14] = fn2012
	m.t0[15] = fn1098
	m.t0[16] = fn1980
	m.t0[17] = fn1972
	m.t0[18] = fn2547
	m.t0[19] = fn2526
	m.t0[20] = fn2524
	m.t0[21] = fn2506
	m.t0[22] = fn2505
	m.t0[23] = fn2504
	m.t0[24] = fn2496
	m.t0[25] = fn2477
	m.t0[26] = fn2476
	m.t0[27] = fn1575
	m.t0[28] = fn2457
	m.t0[29] = fn2448
	m.t0[30] = fn931
	m.t0[31] = fn2454
	m.t0[32] = fn886
	m.t0[33] = fn647
	m.t0[34] = fn647
	m.t0[35] = fn2233
	m.t0[36] = fn2232
	m.t0[37] = fn2231
	m.t0[38] = fn2229
	m.t0[39] = fn2228
	m.t0[40] = fn2227
	m.t0[41] = fn2226
	m.t0[42] = fn2225
	m.t0[43] = fn2224
	m.t0[44] = fn2223
	m.t0[45] = fn2222
	m.t0[46] = fn1281
	m.t0[47] = fn2221
	m.t0[48] = fn2220
	m.t0[49] = fn2219
	m.t0[50] = fn2218
	m.t0[51] = fn2217
	m.t0[52] = fn1281
	m.t0[53] = fn2216
	m.t0[54] = fn2215
	m.t0[55] = fn2213
	m.t0[56] = fn2212
	m.t0[57] = fn2211
	m.t0[58] = fn2208
	m.t0[59] = fn2207
	m.t0[60] = fn2206
	m.t0[61] = fn2205
	m.t0[62] = fn2204
	m.t0[63] = fn2210
	m.t0[64] = fn2203
	m.t0[65] = fn2202
	m.t0[66] = fn2201
	m.t0[67] = fn1244
	m.t0[68] = fn2200
	m.t0[69] = fn2198
	m.t0[70] = fn2197
	m.t0[71] = fn2193
	m.t0[72] = fn2192
	m.t0[73] = fn2191
	m.t0[74] = fn2190
	m.t0[75] = fn2189
	m.t0[76] = fn2209
	m.t0[77] = fn2188
	m.t0[78] = fn2187
	m.t0[79] = fn2185
	m.t0[80] = fn2196
	m.t0[81] = fn2194
	m.t0[82] = fn2184
	m.t0[83] = fn2183
	m.t0[84] = fn2181
	m.t0[85] = fn2180
	m.t0[86] = fn2179
	m.t0[87] = fn2178
	m.t0[88] = fn2177
	m.t0[89] = fn2175
	m.t0[90] = fn2174
	m.t0[91] = fn2173
	m.t0[92] = fn2172
	m.t0[93] = fn2170
	m.t0[94] = fn2169
	m.t0[95] = fn2168
	m.t0[96] = fn2167
	m.t0[97] = fn2165
	m.t0[98] = fn2164
	m.t0[99] = fn2163
	m.t0[100] = fn2162
	m.t0[101] = fn2161
	m.t0[102] = fn2160
	m.t0[103] = fn2159
	m.t0[104] = fn2158
	m.t0[105] = fn2157
	m.t0[106] = fn2156
	m.t0[107] = fn2155
	m.t0[108] = fn1230
	m.t0[109] = fn2154
	m.t0[110] = fn2153
	m.t0[111] = fn2152
	m.t0[112] = fn2151
	m.t0[113] = fn2150
	m.t0[114] = fn2149
	m.t0[115] = fn2148
	m.t0[116] = fn1219
	m.t0[117] = fn2147
	m.t0[118] = fn2146
	m.t0[119] = fn2145
	m.t0[120] = fn2144
	m.t0[121] = fn2143
	m.t0[122] = fn2126
	m.t0[123] = fn2125
	m.t0[124] = fn2124
	m.t0[125] = fn2123
	m.t0[126] = fn2122
	m.t0[127] = fn2121
	m.t0[128] = fn2120
	m.t0[129] = fn2119
	m.t0[130] = fn2118
	m.t0[131] = fn2117
	m.t0[132] = fn2116
	m.t0[133] = fn2115
	m.t0[134] = fn2114
	m.t0[135] = fn2113
	m.t0[136] = fn2112
	m.t0[137] = fn2111
	m.t0[138] = fn2110
	m.t0[139] = fn2142
	m.t0[140] = fn2141
	m.t0[141] = fn2140
	m.t0[142] = fn2139
	m.t0[143] = fn2138
	m.t0[144] = fn2137
	m.t0[145] = fn2136
	m.t0[146] = fn2135
	m.t0[147] = fn2134
	m.t0[148] = fn2133
	m.t0[149] = fn2132
	m.t0[150] = fn2131
	m.t0[151] = fn2130
	m.t0[152] = fn2129
	m.t0[153] = fn2128
	m.t0[154] = fn2127
	m.t0[155] = fn2109
	m.t0[156] = fn2108
	m.t0[157] = fn2107
	m.t0[158] = fn1244
	m.t0[159] = fn2105
	m.t0[160] = fn2083
	m.t0[161] = fn1205
	m.t0[162] = fn2104
	m.t0[163] = fn2103
	m.t0[164] = fn2102
	m.t0[165] = fn2101
	m.t0[166] = fn2100
	m.t0[167] = fn2099
	m.t0[168] = fn2098
	m.t0[169] = fn2097
	m.t0[170] = fn2096
	m.t0[171] = fn2095
	m.t0[172] = fn2094
	m.t0[173] = fn2093
	m.t0[174] = fn2092
	m.t0[175] = fn2091
	m.t0[176] = fn2090
	m.t0[177] = fn2089
	m.t0[178] = fn2088
	m.t0[179] = fn2087
	m.t0[180] = fn2078
	m.t0[181] = fn2106
	m.t0[182] = fn2070
	m.t0[183] = fn2064
	m.t0[184] = fn2063
	m.t0[185] = fn2086
	m.t0[186] = fn2085
	m.t0[187] = fn2080
	m.t0[188] = fn2084
	m.t0[189] = fn2082
	m.t0[190] = fn2081
	m.t0[191] = fn2079
	m.t0[192] = fn2077
	m.t0[193] = fn2076
	m.t0[194] = fn2075
	m.t0[195] = fn2074
	m.t0[196] = fn2073
	m.t0[197] = fn2072
	m.t0[198] = fn2071
	m.t0[199] = fn2069
	m.t0[200] = fn2068
	m.t0[201] = fn2067
	m.t0[202] = fn2066
	m.t0[203] = fn2065
	m.t0[204] = fn2062
	m.t0[205] = fn102
	m.t0[206] = fn77
	m.t0[207] = fn2061
	m.t0[208] = fn824
	m.t0[209] = fn1227
	m.t0[210] = fn833
	m.t0[211] = fn2060
	m.t0[212] = fn1225
	m.t0[213] = fn834
	m.t0[214] = fn822
	m.t0[215] = fn2059
	m.t0[216] = fn1226
	m.t0[217] = fn1229
	m.t0[218] = fn2058
	m.t0[219] = fn2057
	m.t0[220] = fn813
	m.t0[221] = fn1171
	m.t0[222] = fn2056
	m.t0[223] = fn2055
	m.t0[224] = fn2054
	m.t0[225] = fn1169
	m.t0[226] = fn647
	m.t0[227] = fn2053
	m.t0[228] = fn2052
	m.t0[229] = fn2051
	m.t0[230] = fn2050
	m.t0[231] = fn2049
	m.t0[232] = fn2048
	m.t0[233] = fn2047
	m.t0[234] = fn2046
	m.t0[235] = fn2045
	m.t0[236] = fn2044
	m.t0[237] = fn2043
	m.t0[238] = fn2042
	m.t0[239] = fn2041
	m.t0[240] = fn2040
	m.t0[241] = fn2039
	m.t0[242] = fn2038
	m.t0[243] = fn2037
	m.t0[244] = fn2036
	m.t0[245] = fn2035
	m.t0[246] = fn2034
	m.t0[247] = fn2033
	m.t0[248] = fn2032
	m.t0[249] = fn2031
	m.t0[250] = fn2030
	m.t0[251] = fn2029
	m.t0[252] = fn2028
	m.t0[253] = fn2027
	m.t0[254] = fn2026
	m.t0[255] = fn2025
	m.t0[256] = fn2024
}
func initElem0_1(m *Module) {
	m.t0[257] = fn2023
	m.t0[258] = fn1169
	m.t0[259] = fn2022
	m.t0[260] = fn1157
	m.t0[261] = fn2021
	m.t0[262] = fn2020
	m.t0[263] = fn2019
	m.t0[264] = fn612
	m.t0[265] = fn2016
	m.t0[266] = fn2015
	m.t0[267] = fn2014
	m.t0[268] = fn2013
	m.t0[269] = fn2011
	m.t0[270] = fn2010
	m.t0[271] = fn2009
	m.t0[272] = fn2008
	m.t0[273] = fn2007
	m.t0[274] = fn2006
	m.t0[275] = fn2005
	m.t0[276] = fn2004
	m.t0[277] = fn2003
	m.t0[278] = fn2002
	m.t0[279] = fn2001
	m.t0[280] = fn2000
	m.t0[281] = fn1999
	m.t0[282] = fn1998
	m.t0[283] = fn1997
	m.t0[284] = fn1996
	m.t0[285] = fn1157
	m.t0[286] = fn647
	m.t0[287] = fn55
	m.t0[288] = fn877
	m.t0[289] = fn27
	m.t0[290] = fn1994
	m.t0[291] = fn1993
	m.t0[292] = fn1992
	m.t0[293] = fn1991
	m.t0[294] = fn1990
	m.t0[295] = fn1989
	m.t0[296] = fn1988
	m.t0[297] = fn1987
	m.t0[298] = fn1986
	m.t0[299] = fn1985
	m.t0[300] = fn1984
	m.t0[301] = fn1983
	m.t0[302] = fn775
	m.t0[303] = fn1982
	m.t0[304] = fn775
	m.t0[305] = fn1981
	m.t0[306] = fn775
	m.t0[307] = fn1979
	m.t0[308] = fn1978
	m.t0[309] = fn1977
	m.t0[310] = fn1976
	m.t0[311] = fn1975
	m.t0[312] = fn1974
	m.t0[313] = fn1079
	m.t0[314] = fn886
	m.t0[315] = fn1973
	m.t0[316] = fn1971
	m.t0[317] = fn1970
	m.t0[318] = fn1969
	m.t0[319] = fn1968
	m.t0[320] = fn1967
	m.t0[321] = fn1966
	m.t0[322] = fn1965
	m.t0[323] = fn1964
	m.t0[324] = fn1963
	m.t0[325] = fn773
	m.t0[326] = fn1077
	m.t0[327] = fn773
	m.t0[328] = fn1077
	m.t0[329] = fn773
	m.t0[330] = fn1962
	m.t0[331] = fn1961
	m.t0[332] = fn1960
	m.t0[333] = fn1959
	m.t0[334] = fn1958
	m.t0[335] = fn1957
	m.t0[336] = fn1956
	m.t0[337] = fn1955
	m.t0[338] = fn886
	m.t0[339] = fn1954
	m.t0[340] = fn1953
	m.t0[341] = fn1952
	m.t0[342] = fn1951
	m.t0[343] = fn514
	m.t0[344] = fn1950
	m.t0[345] = fn514
	m.t0[346] = fn1949
	m.t0[347] = fn514
	m.t0[348] = fn1948
	m.t0[349] = fn514
	m.t0[350] = fn1947
	m.t0[351] = fn514
	m.t0[352] = fn1946
	m.t0[353] = fn1945
	m.t0[354] = fn1944
	m.t0[355] = fn1943
	m.t0[356] = fn2579
	m.t0[357] = fn2578
	m.t0[358] = fn2577
	m.t0[359] = fn2576
	m.t0[360] = fn1936
	m.t0[361] = fn2575
	m.t0[362] = fn2574
	m.t0[363] = fn1073
	m.t0[364] = fn2573
	m.t0[365] = fn2572
	m.t0[366] = fn2571
	m.t0[367] = fn2570
	m.t0[368] = fn2569
	m.t0[369] = fn2568
	m.t0[370] = fn2567
	m.t0[371] = fn2566
	m.t0[372] = fn2565
	m.t0[373] = fn1079
	m.t0[374] = fn2564
	m.t0[375] = fn2563
	m.t0[376] = fn2562
	m.t0[377] = fn2561
	m.t0[378] = fn2560
	m.t0[379] = fn2559
	m.t0[380] = fn2558
	m.t0[381] = fn2557
	m.t0[382] = fn2556
	m.t0[383] = fn2555
	m.t0[384] = fn2554
	m.t0[385] = fn2553
	m.t0[386] = fn2552
	m.t0[387] = fn2551
	m.t0[388] = fn2550
	m.t0[389] = fn2549
	m.t0[390] = fn2548
	m.t0[391] = fn2546
	m.t0[392] = fn2545
	m.t0[393] = fn2544
	m.t0[394] = fn2543
	m.t0[395] = fn2542
	m.t0[396] = fn2541
	m.t0[397] = fn2540
	m.t0[398] = fn2539
	m.t0[399] = fn2538
	m.t0[400] = fn2537
	m.t0[401] = fn2536
	m.t0[402] = fn2535
	m.t0[403] = fn2530
	m.t0[404] = fn2534
	m.t0[405] = fn2533
	m.t0[406] = fn2532
	m.t0[407] = fn2531
	m.t0[408] = fn2529
	m.t0[409] = fn2528
	m.t0[410] = fn1995
	m.t0[411] = fn2527
	m.t0[412] = fn192
	m.t0[413] = fn2525
	m.t0[414] = fn2523
	m.t0[415] = fn2522
	m.t0[416] = fn2521
	m.t0[417] = fn2520
	m.t0[418] = fn2519
	m.t0[419] = fn2518
	m.t0[420] = fn762
	m.t0[421] = fn2517
	m.t0[422] = fn1936
	m.t0[423] = fn2516
	m.t0[424] = fn762
	m.t0[425] = fn2515
	m.t0[426] = fn2514
	m.t0[427] = fn762
	m.t0[428] = fn2513
	m.t0[429] = fn2512
	m.t0[430] = fn2511
	m.t0[431] = fn2510
	m.t0[432] = fn160
	m.t0[433] = fn160
	m.t0[434] = fn2509
	m.t0[435] = fn2508
	m.t0[436] = fn2507
	m.t0[437] = fn584
	m.t0[438] = fn2503
	m.t0[439] = fn2502
	m.t0[440] = fn2501
	m.t0[441] = fn2500
	m.t0[442] = fn2499
	m.t0[443] = fn2498
	m.t0[444] = fn2497
	m.t0[445] = fn2495
	m.t0[446] = fn1742
	m.t0[447] = fn2494
	m.t0[448] = fn2493
	m.t0[449] = fn2492
	m.t0[450] = fn2491
	m.t0[451] = fn2490
	m.t0[452] = fn2489
	m.t0[453] = fn2488
	m.t0[454] = fn762
	m.t0[455] = fn2485
	m.t0[456] = fn1323
	m.t0[457] = fn2481
	m.t0[458] = fn2482
	m.t0[459] = fn1695
	m.t0[460] = fn2479
	m.t0[461] = fn2484
	m.t0[462] = fn2483
	m.t0[463] = fn1003
	m.t0[464] = fn2480
	m.t0[465] = fn2478
	m.t0[466] = fn1680
	m.t0[467] = fn2475
	m.t0[468] = fn2474
	m.t0[469] = fn1219
	m.t0[470] = fn108
	m.t0[471] = fn1326
	m.t0[472] = fn380
	m.t0[473] = fn2473
	m.t0[474] = fn2472
	m.t0[475] = fn1645
	m.t0[476] = fn2470
	m.t0[477] = fn2471
	m.t0[478] = fn717
	m.t0[479] = fn2469
	m.t0[480] = fn1611
	m.t0[481] = fn2466
	m.t0[482] = fn2468
	m.t0[483] = fn2467
	m.t0[484] = fn160
	m.t0[485] = fn160
	m.t0[486] = fn1645
	m.t0[487] = fn2465
	m.t0[488] = fn2463
	m.t0[489] = fn2462
	m.t0[490] = fn1579
	m.t0[491] = fn2460
	m.t0[492] = fn2458
	m.t0[493] = fn2451
	m.t0[494] = fn2450
	m.t0[495] = fn2449
	m.t0[496] = fn2445
	m.t0[497] = fn961
	m.t0[498] = fn2464
	m.t0[499] = fn2459
	m.t0[500] = fn2461
	m.t0[501] = fn2456
	m.t0[502] = fn2455
	m.t0[503] = fn2453
	m.t0[504] = fn2452
	m.t0[505] = fn2447
	m.t0[506] = fn2446
	m.t0[507] = fn2444
	m.t0[508] = fn2443
	m.t0[509] = fn2442
	m.t0[510] = fn2441
	m.t0[511] = fn2440
	m.t0[512] = fn2439
}
func initElem0_2(m *Module) {
	m.t0[513] = func(m *Module, l0 int32) int32 {
		return m.a.O(m, l0)
	}
	m.t0[514] = fn2412
	m.t0[515] = fn2411
	m.t0[516] = fn2413
	m.t0[517] = fn2414
	m.t0[518] = fn426
	m.t0[519] = fn160
	m.t0[520] = fn2410
	m.t0[521] = fn2409
	m.t0[522] = fn2408
	m.t0[523] = fn2407
	m.t0[524] = fn2406
	m.t0[525] = fn917
	m.t0[526] = fn2404
	m.t0[527] = fn916
	m.t0[528] = fn2403
	m.t0[529] = fn2402
	m.t0[530] = fn2401
	m.t0[531] = fn160
	m.t0[532] = fn160
	m.t0[533] = fn2400
	m.t0[534] = fn2399
	m.t0[535] = fn2398
	m.t0[536] = fn1473
	m.t0[537] = fn2397
	m.t0[538] = fn1473
	m.t0[539] = fn913
	m.t0[540] = fn1466
	m.t0[541] = fn2396
	m.t0[542] = fn2395
	m.t0[543] = fn909
	m.t0[544] = fn2388
	m.t0[545] = fn2389
	m.t0[546] = fn2387
	m.t0[547] = fn2392
	m.t0[548] = fn2391
	m.t0[549] = fn2390
	m.t0[550] = fn908
	m.t0[551] = fn1452
	m.t0[552] = fn2386
	m.t0[553] = fn2385
	m.t0[554] = fn906
	m.t0[555] = fn2384
	m.t0[556] = fn492
	m.t0[557] = fn492
	m.t0[558] = fn492
	m.t0[559] = fn492
	m.t0[560] = fn1367
	m.t0[561] = fn2278
	m.t0[562] = fn2276
	m.t0[563] = fn2274
	m.t0[564] = fn2272
	m.t0[565] = fn2270
	m.t0[566] = fn2268
	m.t0[567] = fn2266
	m.t0[568] = fn2264
	m.t0[569] = fn2262
	m.t0[570] = fn2260
	m.t0[571] = fn2258
	m.t0[572] = fn2256
	m.t0[573] = fn2254
	m.t0[574] = fn2252
	m.t0[575] = fn1371
	m.t0[576] = fn2317
	m.t0[577] = fn997
	m.t0[578] = fn1365
	m.t0[579] = fn2305
	m.t0[580] = fn2304
	m.t0[581] = fn2303
	m.t0[582] = fn2302
	m.t0[583] = fn2301
	m.t0[584] = fn1366
	m.t0[585] = fn2300
	m.t0[586] = fn2299
	m.t0[587] = fn2298
	m.t0[588] = fn1375
	m.t0[589] = fn2296
	m.t0[590] = fn2295
	m.t0[591] = fn2294
	m.t0[592] = fn2293
	m.t0[593] = fn2292
	m.t0[594] = fn160
	m.t0[595] = fn2291
	m.t0[596] = fn2290
	m.t0[597] = fn1354
	m.t0[598] = fn2289
	m.t0[599] = fn2287
	m.t0[600] = fn2286
	m.t0[601] = fn2285
	m.t0[602] = fn2283
	m.t0[603] = fn2281
	m.t0[604] = fn1353
	m.t0[605] = fn2288
	m.t0[606] = fn2394
	m.t0[607] = fn2393
	m.t0[608] = fn2284
	m.t0[609] = fn2282
	m.t0[610] = fn2280
	m.t0[611] = fn380
	m.t0[612] = fn108
	m.t0[613] = fn108
	m.t0[614] = fn2316
	m.t0[615] = fn2315
	m.t0[616] = fn2314
	m.t0[617] = fn2313
	m.t0[618] = fn2312
	m.t0[619] = fn2311
	m.t0[620] = fn2310
	m.t0[621] = fn2309
	m.t0[622] = fn1366
	m.t0[623] = fn2308
	m.t0[624] = fn2307
	m.t0[625] = fn2306
	m.t0[626] = fn108
	m.t0[627] = fn1364
	m.t0[628] = fn1364
	m.t0[629] = fn543
	m.t0[630] = fn612
	m.t0[631] = fn612
	m.t0[632] = fn2297
	m.t0[633] = fn612
	m.t0[634] = fn108
	m.t0[635] = fn1360
	m.t0[636] = fn1359
	m.t0[637] = fn543
	m.t0[638] = fn160
	m.t0[639] = fn160
	m.t0[640] = fn1358
	m.t0[641] = fn655
	m.t0[642] = fn108
	m.t0[643] = fn1360
	m.t0[644] = fn1359
	m.t0[645] = fn543
	m.t0[646] = fn160
	m.t0[647] = fn160
	m.t0[648] = fn1358
	m.t0[649] = fn655
	m.t0[650] = fn108
	m.t0[651] = fn1357
	m.t0[652] = fn1356
	m.t0[653] = fn543
	m.t0[654] = fn160
	m.t0[655] = fn160
	m.t0[656] = fn1355
	m.t0[657] = fn655
	m.t0[658] = fn108
	m.t0[659] = fn1357
	m.t0[660] = fn1356
	m.t0[661] = fn543
	m.t0[662] = fn160
	m.t0[663] = fn160
	m.t0[664] = fn1355
	m.t0[665] = fn655
	m.t0[666] = fn380
	m.t0[667] = fn108
	m.t0[668] = fn2383
	m.t0[669] = fn2382
	m.t0[670] = fn2381
	m.t0[671] = fn380
	m.t0[672] = fn108
	m.t0[673] = fn2380
	m.t0[674] = fn2379
	m.t0[675] = fn2378
	m.t0[676] = fn108
	m.t0[677] = fn2377
	m.t0[678] = fn2376
	m.t0[679] = fn2375
	m.t0[680] = fn2374
	m.t0[681] = fn1424
	m.t0[682] = fn1424
	m.t0[683] = fn2373
	m.t0[684] = fn2372
	m.t0[685] = fn2370
	m.t0[686] = fn2369
	m.t0[687] = fn2368
	m.t0[688] = fn108
	m.t0[689] = fn2367
	m.t0[690] = fn2366
	m.t0[691] = fn2365
	m.t0[692] = fn2364
	m.t0[693] = fn1416
	m.t0[694] = fn1416
	m.t0[695] = fn2363
	m.t0[696] = fn2362
	m.t0[697] = fn2361
	m.t0[698] = fn2360
	m.t0[699] = fn2359
	m.t0[700] = fn108
	m.t0[701] = fn2358
	m.t0[702] = fn2357
	m.t0[703] = fn2356
	m.t0[704] = fn2355
	m.t0[705] = fn2354
	m.t0[706] = fn2353
	m.t0[707] = fn2352
	m.t0[708] = fn2351
	m.t0[709] = fn108
	m.t0[710] = fn2350
	m.t0[711] = fn2349
	m.t0[712] = fn2348
	m.t0[713] = fn2347
	m.t0[714] = fn2346
	m.t0[715] = fn2345
	m.t0[716] = fn2344
	m.t0[717] = fn2343
	m.t0[718] = fn380
	m.t0[719] = fn108
	m.t0[720] = fn1407
	m.t0[721] = fn2342
	m.t0[722] = fn2341
	m.t0[723] = fn2340
	m.t0[724] = fn2339
	m.t0[725] = fn2338
	m.t0[726] = fn2337
	m.t0[727] = fn2279
	m.t0[728] = fn2275
	m.t0[729] = fn2271
	m.t0[730] = fn2259
	m.t0[731] = fn2255
	m.t0[732] = fn2267
	m.t0[733] = fn2263
	m.t0[734] = fn380
	m.t0[735] = fn108
	m.t0[736] = fn1407
	m.t0[737] = fn2336
	m.t0[738] = fn2335
	m.t0[739] = fn2334
	m.t0[740] = fn2333
	m.t0[741] = fn2332
	m.t0[742] = fn2331
	m.t0[743] = fn2277
	m.t0[744] = fn2273
	m.t0[745] = fn2269
	m.t0[746] = fn2257
	m.t0[747] = fn2253
	m.t0[748] = fn2265
	m.t0[749] = fn2261
	m.t0[750] = fn885
	m.t0[751] = fn1352
	m.t0[752] = fn2330
	m.t0[753] = fn885
	m.t0[754] = fn1352
	m.t0[755] = fn2328
	m.t0[756] = fn108
	m.t0[757] = fn662
	m.t0[758] = fn662
	m.t0[759] = fn245
	m.t0[760] = fn245
	m.t0[761] = fn245
	m.t0[762] = fn1397
	m.t0[763] = fn160
	m.t0[764] = fn369
	m.t0[765] = fn369
	m.t0[766] = fn108
	m.t0[767] = fn662
	m.t0[768] = fn662
}
func initElem0_3(m *Module) {
	m.t0[769] = fn245
	m.t0[770] = fn245
	m.t0[771] = fn245
	m.t0[772] = fn1397
	m.t0[773] = fn160
	m.t0[774] = fn369
	m.t0[775] = fn369
	m.t0[776] = fn108
	m.t0[777] = fn661
	m.t0[778] = fn661
	m.t0[779] = fn245
	m.t0[780] = fn245
	m.t0[781] = fn245
	m.t0[782] = fn1396
	m.t0[783] = fn160
	m.t0[784] = fn369
	m.t0[785] = fn369
	m.t0[786] = fn108
	m.t0[787] = fn661
	m.t0[788] = fn661
	m.t0[789] = fn245
	m.t0[790] = fn245
	m.t0[791] = fn245
	m.t0[792] = fn1396
	m.t0[793] = fn160
	m.t0[794] = fn369
	m.t0[795] = fn369
	m.t0[796] = fn108
	m.t0[797] = fn2327
	m.t0[798] = fn2326
	m.t0[799] = fn108
	m.t0[800] = fn2325
	m.t0[801] = fn2324
	m.t0[802] = fn108
	m.t0[803] = fn2323
	m.t0[804] = fn2322
	m.t0[805] = fn108
	m.t0[806] = fn2321
	m.t0[807] = fn2320
	m.t0[808] = fn108
	m.t0[809] = fn1376
	m.t0[810] = fn2319
	m.t0[811] = fn916
	m.t0[812] = fn108
	m.t0[813] = fn1376
	m.t0[814] = fn2318
	m.t0[815] = fn916
	m.t0[816] = fn380
	m.t0[817] = fn2251
	m.t0[818] = fn144
	m.t0[819] = fn380
	m.t0[820] = fn108
	m.t0[821] = fn492
	m.t0[822] = fn492
	m.t0[823] = fn2250
	m.t0[824] = fn2241
	m.t0[825] = fn2244
	m.t0[826] = fn2249
	m.t0[827] = fn108
	m.t0[828] = fn2242
	m.t0[829] = fn2245
	m.t0[830] = fn2248
	m.t0[831] = fn108
	m.t0[832] = fn2243
	m.t0[833] = fn2246
	m.t0[834] = fn2247
	m.t0[835] = fn108
	m.t0[836] = fn2239
	m.t0[837] = fn108
	m.t0[838] = fn2238
	m.t0[839] = fn108
	m.t0[840] = fn2240
	m.t0[841] = fn1324
	m.t0[842] = fn1339
	m.t0[843] = fn2237
	m.t0[844] = fn1339
	m.t0[845] = fn1324
}
func initData_0(m *Module) {
	copy(m.memory[1024:], wasm2goData_data_bin[0:173992])
}

// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &Module{}
	m.memory = memory
	initData_0(m)
}

var _consts = [814]uintptr{183680, 183684, 183672, 183668, 183968, 183696, 183664, 183688, 183676, 183712, 145832, 181008, 147760, 184136, 184148, 184140, 184156, 184108, 184104, 184096, 184100, 184116, 184112, 183700, 184124, 183716, 184152, 183692, 184144, 184120, 184452, 184208, 184448, 181408, 145636, 81941, 184160, 184184, 184628, 186188, 84836, 175752, 175368, 140448, 140432, 140464, 181384, 181276, 140480, 140512, 140576, 140544, 175488, 179588, 179576, 179584, 179580, 174540, 174534, 174538, 174528, 174532, 174530, 181116, 181124, 181360, 175116, 179552, 179560, 179568, 181348, 139392, 136620, 140028, 176192, 175192, 176036, 181064, 176032, 129472, 137648, 137888, 138192, 138464, 138864, 138944, 139024, 138736, 136444, 127008, 127016, 127024, 175576, 179920, 179860, 179896, 179752, 161216, 139156, 139144, 161228, 175360, 175348, 175352, 175356, 175400, 175364, 175412, 175420, 175424, 175428, 175416, 175440, 175444, 175436, 175432, 21979, 13439, 18285, 139280, 175304, 175392, 175312, 175260, 22113, 176048, 176020, 176016, 175760, 176012, 176031, 83992, 161204, 175448, 175384, 127028, 84816, 153440, 174988, 174984, 174688, 181248, 175479, 179700, 179704, 179776, 179784, 179768, 179760, 179720, 179712, 179728, 179744, 179736, 179792, 179556, 15342, 5836, 175396, 175372, 175340, 175344, 183656, 175376, 175748, 175744, 130840, 175660, 175664, 181029, 181024, 179528, 179516, 139448, 139496, 175204, 175200, 175208, 28903, 28904, 176044, 175704, 131136, 129488, 131392, 175228, 129456, 175620, 175248, 175224, 175220, 175216, 175120, 175584, 175108, 175588, 175112, 175236, 175240, 175244, 175252, 175264, 175582, 28901, 175648, 175652, 163352, 163344, 175104, 126480, 126512, 149056, 175540, 161560, 175468, 139904, 139988, 161128, 175172, 175168, 175148, 161140, 161132, 161120, 161124, 139433, 179356, 179352, 139380, 176256, 168144, 166960, 161428, 161440, 27605, 181392, 27617, 181400, 181396, 166928, 166976, 175144, 175176, 175196, 175212, 175232, 175324, 175276, 175268, 175272, 175284, 175280, 175288, 175292, 175296, 175300, 175256, 175308, 175316, 175320, 175328, 175332, 175336, 175380, 175388, 166944, 175756, 139168, 176040, 175564, 145840, 175575, 136320, 136368, 82208, 82944, 82400, 83168, 83392, 81952, 83456, 175152, 175656, 175636, 175644, 129216, 129220, 129224, 129228, 175628, 175596, 175600, 175580, 175581, 149744, 149756, 27412, 27762, 30814, 25663, 140612, 140624, 143392, 179976, 179968, 179960, 175160, 175164, 179816, 179660, 179664, 179684, 174920, 174860, 174856, 175184, 175592, 175136, 175128, 179820, 179824, 139172, 179808, 179812, 179688, 140008, 179640, 179592, 179532, 179524, 179536, 179540, 84785, 179508, 179512, 179484, 179492, 179488, 179480, 179476, 20727, 176052, 176056, 167636, 15000, 18627, 52887, 14609, 21983, 22284, 175712, 175716, 175728, 175672, 175676, 175688, 175536, 132016, 175640, 175608, 175604, 175619, 115040, 175480, 175464, 184624, 184620, 184616, 184612, 184460, 184456, 184464, 184472, 184596, 184468, 185888, 185884, 184288, 184292, 185896, 185892, 184296, 184300, 185904, 185900, 185912, 185908, 184640, 184644, 185920, 185916, 184632, 184636, 185928, 185924, 184648, 184652, 185936, 185932, 185940, 184656, 184660, 185948, 185944, 184664, 184668, 185956, 185952, 184680, 184684, 185964, 185960, 184672, 184676, 185972, 185968, 184688, 184692, 185980, 185976, 185984, 184696, 184700, 186004, 186000, 186008, 184704, 184708, 186032, 186028, 184304, 184308, 186040, 186036, 184312, 184316, 186048, 186044, 184320, 184324, 186056, 186052, 184328, 184332, 186064, 186060, 184368, 184372, 186072, 186068, 184376, 184380, 186080, 186076, 184384, 184388, 186088, 186084, 184392, 184396, 186096, 186092, 184400, 184404, 186104, 186100, 184408, 184412, 186112, 186108, 184416, 184420, 186120, 186116, 184424, 184428, 186128, 186124, 186132, 184336, 184340, 186140, 186136, 186144, 184344, 184348, 186152, 186148, 186156, 184352, 184356, 186164, 186160, 186168, 184360, 184364, 186176, 186172, 184432, 184436, 186184, 186180, 184440, 184444, 153464, 153465, 149936, 148785, 149041, 175472, 148095, 148624, 148140, 148128, 13531, 148056, 8960, 148080, 181172, 181140, 181136, 143456, 143464, 143480, 143472, 143512, 143504, 143496, 143488, 143568, 143576, 181016, 181001, 161500, 179904, 179888, 179872, 179944, 179880, 179868, 179948, 179936, 179928, 179912, 179952, 179864, 179856, 179844, 179836, 179828, 179832, 179840, 179848, 174120, 174128, 179984, 179992, 174136, 175460, 179796, 179800, 179804, 179692, 179696, 175456, 140056, 179676, 179680, 179672, 175117, 179652, 179656, 173836, 179496, 179504, 179500, 5088, 5064, 5056, 5096, 5080, 5072, 5104, 5112, 5128, 5144, 5136, 5120, 4360, 4160, 4256, 179648, 175408, 175404, 4368, 4248, 4240, 5160, 5176, 5152, 5168, 4148, 4144, 173832, 5108, 4384, 4376, 4412, 4408, 4152, 4168, 4176, 4184, 4192, 4208, 4200, 4216, 4232, 4224, 4264, 4312, 4304, 4288, 4296, 4272, 4280, 4344, 4336, 4328, 4320, 84016, 84096, 84368, 84432, 84576, 84640, 84681, 84496, 145836, 179644, 173716, 173720, 179636, 179544, 179548, 173600, 173632, 12903, 20479, 14756, 19484, 179520, 139888, 139880, 139872, 139864, 139856, 139848, 179472, 179468, 179464, 179460, 179456, 179452, 179448, 179444, 179440, 179436, 179424, 179428, 179420, 179416, 179432, 139416, 179348, 179344, 175624, 176260, 176272, 177296, 178320, 139344, 139328, 176208, 176095, 176084, 176100, 176116, 176148, 176164, 176180, 168232, 168216, 168200, 168192, 168168, 168160, 176232, 176216, 176252, 176244, 176111, 176127, 176159, 176175, 176191, 168224, 168208, 176248, 176240, 168184, 168152, 176228, 176212, 176196, 176204, 176200, 161424, 176068, 168176, 176224, 176079, 176132, 176143, 176064, 32285, 176072, 53079, 53080, 136128, 135948, 133216, 135848, 132560, 175632, 160524, 184840, 184852, 184824, 184836, 184808, 184820, 184792, 184804, 184776, 184788, 175004, 184773, 184760, 184772, 174992, 184757, 184756, 184752, 185880, 184748, 184744, 185848, 184740, 184736, 185808, 184732, 184728, 185504, 184724, 184720, 185208, 184716, 184712, 185032, 151888, 150340, 153760, 28992, 28985, 153672, 153664, 153656, 153648, 153632, 153624, 153616, 153560, 153552, 153544, 153536, 153528, 153520, 153512, 153504, 153488, 153484, 153480, 153473, 175484, 161508, 140384, 140416, 161192, 179876, 149748, 149752, 181240, 179408, 179412, 179392, 139588, 179400, 179384, 179376, 179372, 179360, 179368, 179364}

func (m *Module) CallCtors() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn1075(m)
}
func (m *Module) VizSetYInvert(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2438(m, l0)
}
func (m *Module) VizSetReduce(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2437(m, l0)
}
func (m *Module) VizGetGraphvizVersion() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2436(m)
}
func (m *Module) Free(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn24(m, l0)
}
func (m *Module) Malloc(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn77(m, l0)
}
func (m *Module) VizGetPluginList(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2435(m, l0)
}
func (m *Module) VizCreateGraph(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2434(m, l0, l1, l2)
}
func (m *Module) VizReadOneGraph(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2433(m, l0)
}
func (m *Module) VizStringDup(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2432(m, l0, l1)
}
func (m *Module) VizStringDupHtml(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2431(m, l0, l1)
}
func (m *Module) VizStringFree(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2430(m, l0, l1)
}
func (m *Module) VizStringFreeHtml(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2429(m, l0, l1)
}
func (m *Module) VizAddNode(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2428(m, l0, l1)
}
func (m *Module) VizAddEdge(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2427(m, l0, l1, l2)
}
func (m *Module) VizAddSubgraph(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2426(m, l0, l1)
}
func (m *Module) VizSetDefaultGraphAttribute(l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2425(m, l0, l1, l2)
}
func (m *Module) VizSetDefaultNodeAttribute(l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2424(m, l0, l1, l2)
}
func (m *Module) VizSetDefaultEdgeAttribute(l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2423(m, l0, l1, l2)
}
func (m *Module) VizSetAttribute(l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2422(m, l0, l1, l2)
}
func (m *Module) VizFreeGraph(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2421(m, l0)
}
func (m *Module) VizCreateContext() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2420(m)
}
func (m *Module) VizFreeContext(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2419(m, l0)
}
func (m *Module) VizLayout(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2418(m, l0, l1, l2)
}
func (m *Module) VizFreeLayout(l0 int32, l1 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2417(m, l0, l1)
}
func (m *Module) VizResetErrors() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2416(m)
}
func (m *Module) VizRender(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2415(m, l0, l1, l2)
}
func (m *Module) Unnamed_29(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2405(m, l0, l1)
}
func (m *Module) Unnamed_30(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn2236(m, l0)
}
func (m *Module) Unnamed_31(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2235(m, l0)
}
func (m *Module) Unnamed_32() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn2234(m)
}

// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func (m *Module) Memory() []byte {
	return m.memory
}

// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func (m *Module) GrowMemory(pages int32) int32 {
	return memoryGrow(m, pages)
}

// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func (m *Module) ReleaseMemory() {
	releaseMemory(m)
}

// ui32 / ui64 reinterpret a signed integer as its unsigned bit
// equivalent at runtime. Used for the operands of wasm unsigned
// comparisons and shifts (i32.lt_u, i32.shr_u etc.) that may be
// constant expressions — emitting `uint32(int32(-N))` directly fails
// Go's compile-time constant rule because the negative typed constant
// isn't representable in uint32; routing through these function-call
// boundaries forces runtime conversion. An operand that is never
// constant is converted with plain uint32 / uint64 instead.
func ui32(x int32) uint32 { return uint32(x) }

func ui64(x int64) uint64 { return uint64(x) }

// b2i32 materialises a wasm comparison result — an i32 that is 0 or 1 — from
// the Go bool the comparison expression evaluates to.
//
// It exists as a named helper rather than an inline `func() int32 { ... }()`
// because the gcasm backend requires every direct call left in the compiled
// output to be either a package-local FnN or something the Go inliner removed.
// A func literal is normally inlined at its call site, but the inliner gives up
// once the ENCLOSING function grows past its budget — and a single wasm function
// can translate to tens of thousands of lines of Go, as an interpreter's
// bytecode dispatch loop does. The literal is then outlined into a real closure
// symbol (FnN.funcA.funcB), which reaches the assembler as a direct call gcasm
// cannot marshal. A named helper this small is always inlined, and if it ever
// were not, it would fail loudly at its own symbol rather than as a nested
// closure.
func b2i32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

//go:noinline
func wasm_trap_div_zero() { panic("wasm: integer divide by zero") }

//go:noinline
func wasm_trap_int_overflow() { panic("wasm: integer overflow") }

//go:noinline
func wasm_trap_invalid_conv() { panic("wasm: invalid conversion to integer") }

//go:noinline
func wasm_trap_unreachable() { panic("wasm: unreachable") }

// wasm_trap_memory_oob panics with memoryOutOfBounds: the target of the
// memory64 access checks, in generated code and in asm (directly, or
// through the asm bundle's gcasmTrapMemoryOOB).
//
//go:noinline
func wasm_trap_memory_oob() { panic(memoryOutOfBounds{}) }

func i32_div_s(x, y int32) int32 {
	if y == -1 && x == math.MinInt32 {
		wasm_trap_int_overflow()
	}
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i64_div_s(x, y int64) int64 {
	if y == -1 && x == math.MinInt64 {
		wasm_trap_int_overflow()
	}
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i32_div_u(x, y uint32) uint32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i64_div_u(x, y uint64) uint64 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i32_rem_s(x, y int32) int32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	if y == -1 {

		return 0
	}
	return x % y
}

func i64_rem_s(x, y int64) int64 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	if y == -1 {
		return 0
	}
	return x % y
}

func i32_rem_u(x, y uint32) uint32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x % y
}

func i32_rotl(x, y int32) int32 { return int32(bits.RotateLeft32(uint32(x), int(y&31))) }

func i64_rotl(x, y int64) int64 { return int64(bits.RotateLeft64(uint64(x), int(y&63))) }

func f32_min(x, y float32) float32 {
	if x != x || y != y {
		return float32(math.NaN())
	}
	if x < y {
		return x
	}
	if y < x {
		return y
	}

	if x == 0 {
		if math.Signbit(float64(x)) {
			return x
		}
		return y
	}
	return x
}

func f32_max(x, y float32) float32 {
	if x != x || y != y {
		return float32(math.NaN())
	}
	if x > y {
		return x
	}
	if y > x {
		return y
	}
	if x == 0 {
		if math.Signbit(float64(x)) {
			return y
		}
		return x
	}
	return x
}

func f64_min(x, y float64) float64 {
	if x != x || y != y {
		return math.NaN()
	}
	if x < y {
		return x
	}
	if y < x {
		return y
	}
	if x == 0 {
		if math.Signbit(x) {
			return x
		}
		return y
	}
	return x
}

func f64_max(x, y float64) float64 {
	if x != x || y != y {
		return math.NaN()
	}
	if x > y {
		return x
	}
	if y > x {
		return y
	}
	if x == 0 {
		if math.Signbit(x) {
			return y
		}
		return x
	}
	return x
}

func f32_abs(x float32) float32 {
	return math.Float32frombits(math.Float32bits(x) &^ (1 << 31))
}

func f64_abs(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) &^ (1 << 63))
}

func f32_neg(x float32) float32 {
	return math.Float32frombits(math.Float32bits(x) ^ (1 << 31))
}

func f64_neg(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) ^ (1 << 63))
}

func f64_copysign(x, y float64) float64 { return math.Copysign(x, y) }

func i32_trunc_f32_s(x float32) int32 {
	if x != x {
		wasm_trap_invalid_conv()
	}

	if !(x > -2147483904.0 && x < 2147483648.0) {
		wasm_trap_int_overflow()
	}
	return int32(x)
}

func i32_trunc_f64_s(x float64) int32 {
	if x != x {
		wasm_trap_invalid_conv()
	}

	if !(x > -2147483649.0 && x < 2147483648.0) {
		wasm_trap_int_overflow()
	}
	return int32(x)
}

func i32_trunc_f64_u(x float64) int32 {
	if x != x {
		wasm_trap_invalid_conv()
	}
	if !(x > -1.0 && x < 4294967296.0) {
		wasm_trap_int_overflow()
	}
	return int32(uint32(x))
}

func i64_trunc_f64_s(x float64) int64 {
	if x != x {
		wasm_trap_invalid_conv()
	}
	if !(x >= -9223372036854775808.0 && x < 9223372036854775808.0) {
		wasm_trap_int_overflow()
	}
	return int64(x)
}

func i64_trunc_f64_u(x float64) int64 {
	if x != x {
		wasm_trap_invalid_conv()
	}
	if !(x > -1.0 && x < 18446744073709551616.0) {
		wasm_trap_int_overflow()
	}
	return int64(uint64(x))
}

// memorySize returns the current size of m.memory in wasm pages (each
// page is 64 KiB).
func memorySize(m *Module) int32 {
	return int32(m.memSize.Load() >> 16)
}

// wasmMemHardCap is the implementation limit on linear-memory size:
// 65534 pages, two short of wasm32's architectural 65536. Growth past
// it fails with -1 like any resource limit (the JS API allows an
// engine to refuse any grow). Keeping memSize strictly below 2^32
// minus a 128 KiB margin is what makes the coalesced SIMD bounds check
// (simd_v128_load_rng) exact: a group whose unwrapped address range
// reaches past memSize can then never be a group whose members all
// individually landed in bounds via u32 wraparound.
//
// A function rather than a const because the helper extractor carries
// only function declarations into the output (it must stay in sync
// with codegen's wasmMemHardCapBytes).
func wasmMemHardCap() uint64 { return (1 << 32) - (1 << 17) }

// initLinearMemory returns m's linear memory, minBytes long (see
// adoptLinearMemory). It panics when the host refuses the reservation:
// running without one would leave guest accesses unconfined.
func initLinearMemory(m *Module, minBytes, capBytes uint64) []byte {
	mem, err := adoptLinearMemory(m, minBytes, capBytes)
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	return mem
}

// reservationLimit is how far m's memory may grow in the reservation the
// runtime makes for it: linearMemoryLimit, or where each instance has a
// limit of its own (linearMemoryInstanceLimit), m's limit, maxMem, which
// the generated code compares m's memory64 accesses with. The constructor
// sets maxMem before it allocates the memory.
func reservationLimit(m *Module) uint64 {
	if linearMemoryInstanceLimit {
		return min(m.maxMem, linearMemoryLimit)
	}
	return linearMemoryLimit
}

// adoptLinearMemory allocates a linear memory for m: in a guarded reservation
// where the host supports one (see newLinearMemory), recorded in m.memReserve,
// and otherwise on the heap with capBytes capacity. The reservation is not Go
// heap. Its release is tied to m.threads, which m and every wasi-threads agent
// copy of it share (and which, holding pointers, is never a tiny allocation
// whose cleanup could be held back by its neighbours), so it is released once
// none of them is reachable — and a slice of it is valid only while one is.
func adoptLinearMemory(m *Module, minBytes, capBytes uint64) ([]byte, error) {
	mem, reserve, err := newLinearMemory(minBytes, capBytes, reservationLimit(m))
	if err != nil {
		return nil, err
	}
	if reserve != nil {
		m.memReserve = reserve
		c := runtime.AddCleanup(m.threads, releaseLinearMemory, reserve)
		m.threads.memCleanup = &c
	}
	return mem, nil
}

// releaseMemory gives back now the reservation the runtime made for m's
// memory, instead of when the garbage collector finds the instance
// unreachable: a reservation is address space, which a process that makes
// instances faster than it collects them runs out of. The caller vouches
// that nothing runs the instance's code or touches its memory any more;
// the instance is left without a memory. A memory the constructor was
// handed stays its caller's to release, and heap memory the collector's.
// Once the runtime has made a reservation for m, the memory never moves
// again, so the reservation is m.memReserve.
func releaseMemory(m *Module) {
	c := m.threads.memCleanup

	if c == nil || m.memReserve == nil {
		return
	}
	c.Stop()
	m.threads.memCleanup = nil
	reserve := m.memReserve
	m.memory, m.memReserve, m.M = nil, nil, nil
	m.memSize.Store(0)
	releaseLinearMemory(reserve)
}

// adoptCallerMemory returns the memory a constructor was handed, memSize
// bytes of which are the guest's, as the instance's memory; shared tells a
// shared memory, whose slice spans the whole memory handed in.
//
// Where memory is not guarded it is taken as it is. A mapping of
// linearmem's (SharedImage.Memory, MapMemory, ForkMemory) is taken in
// place: the pages past it fault, and those past memory.size are closed
// too, so that an access there traps; memory.grow opens them again as far
// as the mapping reaches (m.memReserve) and moves the memory into a
// reservation of the instance's own past that, as it moves a Go
// allocation: a mapping of a file has no file under its reservation's
// tail. The mapping stays its caller's to release. A shared
// memory's pages stay open as far as the mapping: other agents use them as
// memSize grows. Any other memory (a Go allocation) has nothing past it to
// fault on, so its first memSize bytes are copied into a reservation of the
// instance's own, which grows as far as the memory handed in; that memory
// is then no longer the guest's.
func adoptCallerMemory(m *Module, memory []byte, memSize uint64, shared bool) []byte {
	if !guardedLinearMemory {
		return memory
	}
	if reserve, ok := linearMappingReservation(memory); ok {
		if linearMemoryInstanceLimit {

			m.maxMem = min(m.maxMem, uint64(len(reserve))-linearMemoryGuard)
		}
		if shared {
			return memory
		}
		if err := decommitLinearMemory(reserve, memSize, uint64(len(memory))); err != nil {
			panic("wasm2go: " + err.Error())
		}
		m.memReserve = reserve[:len(memory)]
		return reserve[:memSize:memSize]
	}
	if memSize > linearMemoryLimit {
		panic("wasm2go: memory size exceeds the memory's limit")
	}
	open := memSize
	if shared {
		open = min(uint64(len(memory)), linearMemoryLimit)
	}
	mem, err := adoptLinearMemory(m, open, uint64(len(memory)))
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	copy(mem, memory[:memSize])
	return mem
}

// memoryAccessTrap maps a value recovered at an export entry point: a memory
// fault inside m's guarded linear-memory reservation is a guest out-of-bounds
// access and becomes the wasm trap, any other fault is a host bug and is
// re-raised, and every other value passes through unchanged.
func memoryAccessTrap(m *Module, r any) any {
	f, ok := r.(interface{ Addr() uintptr })
	if !ok {
		return r
	}
	if guardedLinearMemory && uint64(f.Addr()-uintptr(m.M)) < reservationLimit(m)+linearMemoryGuard {
		return memoryOutOfBounds{}
	}
	panic(r)
}

// setPanicOnFault is debug.SetPanicOnFault for the generated entry points,
// which call it without importing runtime/debug next to parameters named
// after the module's imports.
func setPanicOnFault(enabled bool) bool { return debug.SetPanicOnFault(enabled) }

// memoryGrow grows m.memory by n wasm pages (64 KiB each). Returns the
// previous page count, or -1 if the new size would exceed maxMem or
// wasmMemHardCap. n may be 0, which simply returns the current size.
//
// len(m.memory) must always equal the exact wasm memory size (memory.size
// and every bounds check depend on it), but the backing array is grown
// GEOMETRICALLY: a sequence of small memory.grow calls — which a C++ heap
// does constantly during start-up — would otherwise reallocate and recopy
// the whole linear memory on every page, i.e. O(n^2) total copying. Spare
// capacity makes the common grow a zero-copy reslice and amortizes the
// reallocations to O(n).
func memoryGrow(m *Module, n int32) int32 {

	m.memMu.Lock()
	defer m.memMu.Unlock()
	cur := m.memSize.Load()
	prev := int32(cur >> 16)
	if n == 0 {
		return prev
	}
	if n < 0 {
		return -1
	}
	want := cur + uint64(n)*65536
	if m.maxMem != 0 && want > m.maxMem {
		return -1
	}
	if want > wasmMemHardCap() {
		return -1
	}
	if m.memShared {

		if want > uint64(len(m.memory)) {
			return -1
		}
		m.memSize.Store(want)
		return prev
	}
	if m.memReserve != nil && want <= uint64(len(m.memReserve)) {

		if err := commitLinearMemory(m.memReserve, cur, want); err != nil {

			println("wasm2go: memory.grow:", err.Error())
			return -1
		}
		m.memory = m.memReserve[:want:want]
		m.memSize.Store(want)
		return prev
	}
	if want <= uint64(cap(m.memory)) {

		m.memory = m.memory[:want]
		m.memSize.Store(want)
		return prev
	}

	newCap := uint64(cap(m.memory)) * 2
	if newCap < want {
		newCap = want
	}
	if m.maxMem != 0 && newCap > m.maxMem {
		newCap = m.maxMem
	}
	if newCap > wasmMemHardCap() {
		newCap = wasmMemHardCap()
	}

	grown, err := adoptLinearMemory(m, want, newCap)
	if err != nil {

		println("wasm2go: memory.grow:", err.Error())
		return -1
	}
	copy(grown, m.memory)
	m.memory = grown
	m.memSize.Store(want)

	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	return prev
}

// accessMemory runs f with the module's current linear memory while
// holding the same lock memoryGrow takes to mutate the memory slice
// header or relocate its backing array. It is the ONE safe way to
// touch linear memory from OUTSIDE the module's execution goroutine —
// e.g. a watchdog goroutine raising CPython's eval-breaker bit while
// an evaluation is running. For the duration of f the memory can
// neither be resliced nor relocated, so f's writes land in the array
// the guest observes; a grow that raced in just before blocks until f
// returns and then copies f's writes forward with the rest of the
// contents. Determinism notes for callers:
//
//   - f MUST NOT call back into the module or into memoryGrow — that
//     would self-deadlock.
//   - f should be short: a running guest blocks inside memory.grow
//     until f returns (ordinary guest loads/stores do not block).
//   - Bytes the guest reads or writes concurrently with f (that is
//     the point of an eval-breaker-style flag) are exchanged with
//     plain single-word accesses; keep such shared words
//     word-aligned and word-sized.
func accessMemory(m *Module, f func(mem []byte)) {
	m.memMu.Lock()
	defer m.memMu.Unlock()
	f(m.memory)
}

func i32_div_u_s(x, y int32) int32 { return int32(i32_div_u(uint32(x), uint32(y))) }
func i32_rem_u_s(x, y int32) int32 { return int32(i32_rem_u(uint32(x), uint32(y))) }
func i64_div_u_s(x, y int64) int64 { return int64(i64_div_u(uint64(x), uint64(y))) }

// The explicit same-type conversions are NOT redundant: they are
// rounding points. Once these helpers inline, gc is free to fuse a
// multiply feeding an add into a single FMA — legal Go, but wasm
// requires every operation individually rounded, and a fused result
// diverges from every wasm runtime (bitwise, and observably in greedy
// sampling). A float conversion forces the intermediate rounding and
// forbids the fusion (spec: Conversions, "rounds to the precision of
// the target type"; the same rule math.FMA documents).
func f32_add(x, y float32) float32 { return float32(x + y) }
func f32_sub(x, y float32) float32 { return float32(x - y) }
func f32_mul(x, y float32) float32 { return float32(x * y) }
func f32_div(x, y float32) float32 { return float32(x / y) }
func f64_add(x, y float64) float64 { return float64(x + y) }
func f64_sub(x, y float64) float64 { return float64(x - y) }
func f64_mul(x, y float64) float64 { return float64(x * y) }
func f64_div(x, y float64) float64 { return float64(x / y) }

func i32_clz(x int32) int32 { return int32(bits.LeadingZeros32(uint32(x))) }
func i32_ctz(x int32) int32 { return int32(bits.TrailingZeros32(uint32(x))) }

func i64_clz(x int64) int64 { return int64(bits.LeadingZeros64(uint64(x))) }

func f64_ceil(x float64) float64 { return math.Ceil(x) }

func f64_floor(x float64) float64 { return math.Floor(x) }

func f64_trunc(x float64) float64 { return math.Trunc(x) }
func f32_sqrt(x float32) float32  { return float32(math.Sqrt(float64(x))) }
func f64_sqrt(x float64) float64  { return math.Sqrt(x) }

func f32_eq(x, y float32) int32 {
	if x == y {
		return 1
	}
	return 0
}
func f32_ne(x, y float32) int32 {
	if x != y {
		return 1
	}
	return 0
}
func f32_lt(x, y float32) int32 {
	if x < y {
		return 1
	}
	return 0
}
func f32_gt(x, y float32) int32 {
	if x > y {
		return 1
	}
	return 0
}
func f32_le(x, y float32) int32 {
	if x <= y {
		return 1
	}
	return 0
}
func f32_ge(x, y float32) int32 {
	if x >= y {
		return 1
	}
	return 0
}

func f64_eq(x, y float64) int32 {
	if x == y {
		return 1
	}
	return 0
}
func f64_ne(x, y float64) int32 {
	if x != y {
		return 1
	}
	return 0
}
func f64_lt(x, y float64) int32 {
	if x < y {
		return 1
	}
	return 0
}
func f64_gt(x, y float64) int32 {
	if x > y {
		return 1
	}
	return 0
}
func f64_le(x, y float64) int32 {
	if x <= y {
		return 1
	}
	return 0
}
func f64_ge(x, y float64) int32 {
	if x >= y {
		return 1
	}
	return 0
}

func i32_wrap_i64(x int64) int32       { return int32(x) }
func i64_extend_i32_s(x int32) int64   { return int64(x) }
func i64_extend_i32_u(x int32) int64   { return int64(uint32(x)) }
func f32_demote_f64(x float64) float32 { return float32(x) }
func f64_promote_f32(x float32) float64 {

	if math.IsNaN(float64(x)) {

		return float64(x)
	}
	return float64(x)
}

func f32_convert_i32_s(x int32) float32 { return float32(x) }
func f32_convert_i32_u(x int32) float32 { return float32(uint32(x)) }

func f32_convert_i64_u(x int64) float32 { return float32(uint64(x)) }
func f64_convert_i32_s(x int32) float64 { return float64(x) }
func f64_convert_i32_u(x int32) float64 { return float64(uint32(x)) }
func f64_convert_i64_s(x int64) float64 { return float64(x) }
func f64_convert_i64_u(x int64) float64 { return float64(uint64(x)) }

func i32_reinterpret_f32(x float32) int32 { return int32(math.Float32bits(x)) }
func i64_reinterpret_f64(x float64) int64 { return int64(math.Float64bits(x)) }
func f32_reinterpret_i32(x int32) float32 { return math.Float32frombits(uint32(x)) }
func f64_reinterpret_i64(x int64) float64 { return math.Float64frombits(uint64(x)) }

func i32_extend8_s(x int32) int32  { return int32(int8(x)) }
func i32_extend16_s(x int32) int32 { return int32(int16(x)) }

func i64_extend32_s(x int64) int64 { return int64(int32(x)) }

// stopAgents ends the waits of m's agents on its memory with end, the end of
// the instance (threadPool.stop). The WASI host calls it when the instance
// ends.
func stopAgents(m *Module, end any) { m.threads.stop(end) }

// onAgentEnd has ended told of each agent of m's instance whose goroutine has
// returned, with the agent's module, once it has: the WASI host forgets the
// thread then. The last call's ended is the one.
func onAgentEnd(m *Module, ended func(agent *Module)) {
	m.threads.parkMu.Lock()
	defer m.threads.parkMu.Unlock()
	m.threads.ended = ended
}

var spinAgents int32
var spinOversubscribed uint32

type threadPool struct {
	nextTID atomic.Int32
	wg      sync.WaitGroup

	parkMu sync.Mutex
	parked map[uint64][]chan struct{}
	// end is what the instance ended with once it has (stop): the waits on
	// its memory end with it. Guarded by parkMu.
	end any
	// ended is told of each agent whose goroutine has returned
	// (onAgentEnd). Guarded by parkMu.
	ended func(agent *Module)
	// parkedHook, when not nil, is told the address of each wait once it is
	// parked: a test's notice that a waiter is there to be released.
	parkedHook chan<- uint64
	// memCleanup releases the reservation the runtime made for the
	// instance's memory once neither the Module nor an agent copy of it is
	// reachable (adoptLinearMemory); releaseMemory stops it when it gives
	// the reservation back first, so that it cannot unmap a later mapping
	// at the same address. Nil when the runtime made no reservation, or
	// once it has been given back.
	memCleanup *runtime.Cleanup
}

// stop ends the waits of the agents on the memory once the instance has
// ended with end, the panic value its threads unwind with: every parked
// waiter is released, and a wait that is released or begins from then on
// panics with end. The first end is the one.
func (p *threadPool) stop(end any) {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	if p.end != nil {
		return
	}
	p.end = end
	for _, waiters := range p.parked {
		for _, ch := range waiters {
			close(ch)
		}
	}
	p.parked = nil
}

// endIfStopped panics with the end of the instance once it has ended (stop).
func (p *threadPool) endIfStopped() {
	p.parkMu.Lock()
	end := p.end
	p.parkMu.Unlock()
	if end != nil {
		panic(end)
	}
}

// agentEnded tells the ended of onAgentEnd, if any, of agent, whose goroutine
// is returning.
func (p *threadPool) agentEnded(agent *Module) {
	p.parkMu.Lock()
	ended := p.ended
	p.parkMu.Unlock()
	if ended != nil {
		ended(agent)
	}
}

// wake releases up to count waiters on ea and reports how many it woke.
func (p *threadPool) wake(ea uint64, count int32) int32 {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	waiters := p.parked[ea]
	n := int32(len(waiters))
	if count >= 0 && count < n {
		n = count
	}
	for _, ch := range waiters[:n] {
		close(ch)
	}
	if int(n) == len(waiters) {
		delete(p.parked, ea)
	} else {
		p.parked[ea] = waiters[n:]
	}
	return n
}

// memoryOutOfBounds is the trap value of every out-of-bounds linear-memory
// access: a wasm32 access faulting in its guard reservation, a memory64
// access past its memory, and the range checks of the bulk, atomic and SIMD
// helpers. It is an error: Inv_* entry points wrap it (%w) into the error
// they return, and direct exports and constructors panic with it. The type
// is unexported, so only code inside the generated package can name it;
// there all its values are equal and compare with == or errors.Is.
type memoryOutOfBounds struct{}

func (memoryOutOfBounds) Error() string { return "wasm: memory access out of bounds" }

// saveGlobals returns the module's mutable globals, in a form that can be handed back
// to restoreGlobals. It is how a snapshot of an instance captures the state that does not
// live in linear memory.
func saveGlobals(m *Module) []uint64 {
	g := make([]uint64, 1)
	g[0] = uint64(uint32(m.g0))
	return g
}

// restoreGlobals puts a snapshot's globals back. A snapshot from a different module (or a
// different build of the same one) has a different global count; rather than
// index out of bounds, take what fits and leave the rest at their declared
// initializers.
func restoreGlobals(m *Module, g []uint64) {
	if len(g) != 1 {
		return
	}
	m.g0 = int32(uint32(g[0]))
}

//go:embed data.bin
var wasm2goData_data_bin []byte
