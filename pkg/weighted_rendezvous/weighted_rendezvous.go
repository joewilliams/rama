package weighted_rendezvous

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"net/netip"

	"github.com/joewilliams/rama/pkg/util"
	"github.com/zeebo/xxh3"
)

const multiple = 100

type member struct {
	addr   netip.Addr
	weight uint64
	bytes  []byte
}

type Table struct {
	members []member
	size    uint64
	key     uint64
	table   []netip.Addr
}

func New(key uint64, membersMap map[netip.Addr]uint64) (Table, error) {
	return NewWithTableSize(key, util.NextPowerOf2(uint64(len(membersMap)*multiple)), membersMap)
}

func NewWithTableSize(key uint64, size uint64, membersMap map[netip.Addr]uint64) (Table, error) {
	if size == 0 {
		return Table{}, fmt.Errorf("size is zero")
	}

	if len(membersMap) < 1 {
		return Table{}, fmt.Errorf("too few members: %v", len(membersMap))
	}

	if key == 0 {
		key = rand.Uint64()
	}

	members := make([]member, 0, len(membersMap))
	for k, v := range membersMap {
		members = append(members, member{addr: k, weight: v, bytes: k.AsSlice()})
	}

	table := Table{
		key:     key,
		members: members,
		size:    size,
	}

	table.generateTable()

	return table, nil
}

func (t *Table) Key() uint64 {
	return t.key
}

func (t *Table) Get(addr netip.Addr) netip.Addr {
	return t.table[t.xxhash(addr.AsSlice())&uint64(t.size-1)]
}

func (t *Table) Add(addr netip.Addr, weight uint64) error {
	found := false
	for _, member := range t.members {
		if member.addr == addr {
			found = true
			break
		}
	}

	if found {
		return fmt.Errorf("%v already exists", addr.String())
	}

	t.members = append(t.members, member{addr: addr, weight: weight, bytes: addr.AsSlice()})

	t.generateTable()

	return nil
}

func (t *Table) Delete(addr netip.Addr) {
	newMembers := make([]member, 0, len(t.members))
	for _, member := range t.members {
		if member.addr != addr {
			newMembers = append(newMembers, member)
		}
	}
	t.members = newMembers
	t.generateTable()
}

func (t *Table) Set(addr netip.Addr, weight uint64) error {
	found := false
	for m, member := range t.members {
		if member.addr == addr {
			t.members[m].weight = weight
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("%v not found", addr.String())
	}

	t.generateTable()

	return nil
}

func (t *Table) generateTable() {
	bI := make([]byte, 8)
	table := make([]netip.Addr, t.size)
	data := make([]byte, 0, 20) // 16+4 enough for v6 addr + bI

	for i := uint64(0); i < t.size; i++ {
		var highScore float64
		var highMember netip.Addr

		binary.LittleEndian.PutUint64(bI, i)

		for _, member := range t.members {
			// hash the entry plus the table row index
			data = append(data, member.bytes...)
			data = append(data, bI...)
			sum := t.xxhash(data)
			data = data[:0] // clear it out before we use it again

			score := sumToScore(sum, member.weight)

			if score > highScore {
				highScore = score
				highMember = member.addr
			}
		}

		table[i] = highMember
	}

	t.table = table
}

func (t *Table) xxhash(data []byte) uint64 {
	return xxh3.HashSeed(data, t.key)
}

func sumToScore(sum uint64, weight uint64) float64 {
	// this seems to work but what do i know i am just a dog at at computer
	// https://github.com/golang/go/issues/12290
	// we need to convert the uint64 sum to a uniformly random float64
	// the top 53 bits give a value in [0, 1)
	floatSum := float64(sum>>11) * float64(1.0/9007199254740992.0)
	return (1.0 / -math.Log(floatSum)) * float64(weight)
}
