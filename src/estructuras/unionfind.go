package estructuras

// HP: estructura de datos para gestionar conjuntos disjuntos
type UnionFind struct {
	parent map[string]string
	rank   map[string]int
}

func NuevoUnionFind() *UnionFind {
	return &UnionFind{
		parent: make(map[string]string),
		rank:   make(map[string]int),
	}
}

// Agregar: crea la entrada para un elemento si no existe
func (uf *UnionFind) Agregar(x string) {
	if _, ok := uf.parent[x]; !ok {
		uf.parent[x] = x
		uf.rank[x] = 0
	}
}

// Encontrar con compresión de caminos
func (uf *UnionFind) Encontrar(x string) string {
	p, ok := uf.parent[x]
	if !ok {
		// si no existe lo agrego y retorno como su propio padre
		uf.Agregar(x)
		return x
	}
	if p != x {
		uf.parent[x] = uf.Encontrar(p)
	}
	return uf.parent[x]
}

// Unir por rango
func (uf *UnionFind) Unir(x, y string) {
	uf.Agregar(x)
	uf.Agregar(y)

	rx := uf.Encontrar(x)
	ry := uf.Encontrar(y)

	if rx == ry {
		return
	}

	if uf.rank[rx] < uf.rank[ry] {
		uf.parent[rx] = ry
	} else if uf.rank[rx] > uf.rank[ry] {
		uf.parent[ry] = rx
	} else {
		uf.parent[ry] = rx
		uf.rank[rx]++
	}
}

// Conectados devuelve si comparten la misma raíz
func (uf *UnionFind) Conectados(x, y string) bool {
	if _, ok := uf.parent[x]; !ok {
		return false
	}
	if _, ok := uf.parent[y]; !ok {
		return false
	}
	return uf.Encontrar(x) == uf.Encontrar(y)
}
