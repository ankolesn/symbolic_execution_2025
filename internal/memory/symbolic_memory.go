package memory

import (
	"fmt"
	"symbolic-execution-course/internal/symbolic"
)

type Memory interface {
	Allocate(tpe symbolic.ExpressionType) *symbolic.Ref
	AssignField(ref *symbolic.Ref, fieldIdx int, value symbolic.SymbolicExpression)
	GetFieldValue(ref *symbolic.Ref, fieldIdx int) symbolic.SymbolicExpression
	AssignToArray(ref *symbolic.Ref, index int, value symbolic.SymbolicExpression)
	GetFromArray(ref *symbolic.Ref, index int) symbolic.SymbolicExpression
	AllocateStruct(fieldCount int) *symbolic.Ref
	AllocateArray(length int) *symbolic.Ref
	GetArrayLength(ref *symbolic.Ref) int
	CreateAlias(original *symbolic.Ref, aliasID int) *symbolic.Ref
	Copy() Memory
}

type SymbolicMemory struct {
	objects      map[int]*MemoryObject
	nextObjectID int
	aliases      map[int]int
	arrayLengths map[int]int
	structFields map[int]map[string]int
}

type MemoryObject struct {
	Type   symbolic.ExpressionType
	Value  symbolic.SymbolicExpression
	Fields map[int]symbolic.SymbolicExpression
	Elems  map[int]symbolic.SymbolicExpression
}

func NewSymbolicMemory() *SymbolicMemory {
	return &SymbolicMemory{
		objects:      make(map[int]*MemoryObject),
		nextObjectID: 1,
		aliases:      make(map[int]int),
		arrayLengths: make(map[int]int),
	}
}

func (sm *SymbolicMemory) Allocate(tpe symbolic.ExpressionType) *symbolic.Ref {
	id := sm.nextObjectID
	sm.nextObjectID++

	obj := &MemoryObject{
		Type:   tpe,
		Value:  nil,
		Fields: make(map[int]symbolic.SymbolicExpression),
		Elems:  make(map[int]symbolic.SymbolicExpression),
	}

	switch tpe {
	case symbolic.IntType:
		obj.Value = symbolic.NewIntConstant(0)
	case symbolic.BoolType:
		obj.Value = symbolic.NewBoolConstant(false)
	case symbolic.RefType:
		obj.Value = symbolic.NewIntConstant(0)
	case symbolic.StructType:
	case symbolic.ArrayType:
	}

	sm.objects[id] = obj

	return symbolic.NewRef(id, tpe)
}

func (sm *SymbolicMemory) getOriginalID(ref *symbolic.Ref) int {
	if ref.ID == 0 {
		return 0
	}
	if originalID, exists := sm.aliases[ref.ID]; exists {
		return originalID
	}
	return ref.ID
}

func (sm *SymbolicMemory) GetFieldCount(ref *symbolic.Ref) int {
	originalID := sm.getOriginalID(ref)
	obj, exists := sm.objects[originalID]
	if !exists {
		return 0
	}

	if obj.Type == symbolic.StructType {
		return len(obj.Fields)
	}
	return 0
}

func (sm *SymbolicMemory) Copy() Memory {
	newMem := &SymbolicMemory{
		objects:      make(map[int]*MemoryObject),
		nextObjectID: sm.nextObjectID,
		aliases:      make(map[int]int),
		arrayLengths: make(map[int]int),
		structFields: make(map[int]map[string]int),
	}

	for id, obj := range sm.objects {
		newObj := &MemoryObject{
			Type:   obj.Type,
			Value:  obj.Value,
			Fields: make(map[int]symbolic.SymbolicExpression),
			Elems:  make(map[int]symbolic.SymbolicExpression),
		}

		for k, v := range obj.Fields {
			newObj.Fields[k] = v
		}

		for k, v := range obj.Elems {
			newObj.Elems[k] = v
		}

		newMem.objects[id] = newObj
	}

	for k, v := range sm.aliases {
		newMem.aliases[k] = v
	}

	for k, v := range sm.arrayLengths {
		newMem.arrayLengths[k] = v
	}

	for k, v := range sm.structFields {
		fieldMap := make(map[string]int)
		for name, idx := range v {
			fieldMap[name] = idx
		}
		newMem.structFields[k] = fieldMap
	}

	return newMem
}

func (sm *SymbolicMemory) AssignField(ref *symbolic.Ref, fieldIdx int, value symbolic.SymbolicExpression) {
	if ref.ID == 0 {
		return
	}

	originalID := sm.getOriginalID(ref)
	obj, exists := sm.objects[originalID]
	if !exists {
		panic(fmt.Sprintf("Объект с ID %d не найден", originalID))
	}

	fmt.Printf("DEBUG AssignField: объект тип %v, fieldIdx=%d\n", obj.Type, fieldIdx)

	switch obj.Type {
	case symbolic.StructType:
		obj.Fields[fieldIdx] = value
	case symbolic.ArrayType:
		obj.Elems[fieldIdx] = value
		fmt.Printf("DEBUG AssignField: записано в массив элемент [%d] = %v\n", fieldIdx, value)
	case symbolic.IntType, symbolic.BoolType, symbolic.RefType:
		obj.Value = value
	default:
		obj.Value = value
	}
}

func (sm *SymbolicMemory) GetFieldValue(ref *symbolic.Ref, fieldIdx int) symbolic.SymbolicExpression {
	if ref.ID == 0 {
		return symbolic.NewIntConstant(0)
	}
	fmt.Printf("DEBUG GetFieldValue: запрос для ref_%d, поле %d\n", ref.ID, fieldIdx)

	originalID := sm.getOriginalID(ref)
	obj, exists := sm.objects[originalID]
	if !exists {
		fmt.Printf("DEBUG GetFieldValue: объект %d не найден, возвращаем 0\n", originalID)
		return symbolic.NewIntConstant(0)
	}

	fmt.Printf("DEBUG GetFieldValue: объект найден, тип %v\n", obj.Type)

	switch obj.Type {
	case symbolic.StructType:
		value, exists := obj.Fields[fieldIdx]
		if !exists {
			fmt.Printf("DEBUG GetFieldValue: поле %d не найдено в структуре, возвращаем 0\n", fieldIdx)
			return symbolic.NewIntConstant(0)
		}
		return value
	case symbolic.ArrayType:
		value, exists := obj.Elems[fieldIdx]
		if !exists {
			fmt.Printf("DEBUG GetFieldValue: элемент %d не найден в массиве, возвращаем 0\n", fieldIdx)
			return symbolic.NewIntConstant(0)
		}
		return value
	case symbolic.IntType, symbolic.BoolType, symbolic.RefType:
		if obj.Value == nil {
			fmt.Printf("DEBUG GetFieldValue: значение объекта nil, возвращаем 0\n")
			return symbolic.NewIntConstant(0)
		}
		fmt.Printf("DEBUG GetFieldValue: возвращаем значение %v\n", obj.Value)
		return obj.Value
	default:
		if obj.Value == nil {
			fmt.Printf("DEBUG GetFieldValue: значение объекта nil (по умолчанию), возвращаем 0\n")
			return symbolic.NewIntConstant(0)
		}
		return obj.Value
	}
}

func (sm *SymbolicMemory) AssignToArray(ref *symbolic.Ref, index int, value symbolic.SymbolicExpression) {
	if ref.ID == 0 {
		return
	}
	originalID := sm.getOriginalID(ref)
	obj, exists := sm.objects[originalID]
	if !exists {
		panic(fmt.Sprintf("Объект с ID %d не найден", originalID))
	}

	if obj.Type != symbolic.ArrayType {
		panic("Попытка присвоить элемент не-массиву")
	}

	obj.Elems[index] = value
}

func (sm *SymbolicMemory) GetFromArray(ref *symbolic.Ref, index int) symbolic.SymbolicExpression {
	if ref.ID == 0 {
		return symbolic.NewIntConstant(0)
	}
	originalID := sm.getOriginalID(ref)
	obj, exists := sm.objects[originalID]
	if !exists {
		panic(fmt.Sprintf("Объект с ID %d не найден", originalID))
	}

	if obj.Type != symbolic.ArrayType {
		panic("Попытка прочитать элемент не-массива")
	}

	value, exists := obj.Elems[index]
	if !exists {
		return symbolic.NewIntConstant(0)
	}

	return value
}

func (sm *SymbolicMemory) CreateAlias(original *symbolic.Ref, aliasID int) *symbolic.Ref {
	originalID := sm.getOriginalID(original)
	sm.aliases[aliasID] = originalID
	return symbolic.NewRef(aliasID, original.ExprType)
}

func (sm *SymbolicMemory) String() string {
	result := "Symbolic Memory State:\n"

	for id, obj := range sm.objects {
		result += fmt.Sprintf("  Object %d (%s):\n", id, obj.Type.String())

		switch obj.Type {
		case symbolic.StructType:
			for fieldIdx, field := range obj.Fields {
				result += fmt.Sprintf("    Field[%d]: %s\n", fieldIdx, field.String())
			}
		case symbolic.ArrayType:
			for index, elem := range obj.Elems {
				result += fmt.Sprintf("    Elem[%d]: %s\n", index, elem.String())
			}
		case symbolic.IntType, symbolic.BoolType, symbolic.RefType:
			if obj.Value != nil {
				result += fmt.Sprintf("    Value: %s\n", obj.Value.String())
			} else {
				result += fmt.Sprintf("    Value: <nil>\n")
			}
		default:
			result += fmt.Sprintf("    Simple type: %s\n", obj.Type.String())
		}
	}

	result += "Aliases:\n"
	for alias, original := range sm.aliases {
		result += fmt.Sprintf("  %d -> %d\n", alias, original)
	}

	return result
}

func (sm *SymbolicMemory) AllocateStruct(fieldCount int) *symbolic.Ref {
	id := sm.nextObjectID
	sm.nextObjectID++

	obj := &MemoryObject{
		Type:   symbolic.StructType,
		Value:  nil,
		Fields: make(map[int]symbolic.SymbolicExpression),
		Elems:  make(map[int]symbolic.SymbolicExpression),
	}

	for i := 0; i < fieldCount; i++ {
		obj.Fields[i] = symbolic.NewIntConstant(0)
	}

	sm.objects[id] = obj
	return symbolic.NewRef(id, symbolic.StructType)
}

func (sm *SymbolicMemory) GetArrayLength(ref *symbolic.Ref) int {
	originalID := sm.getOriginalID(ref)
	if length, exists := sm.arrayLengths[originalID]; exists {
		return length
	}
	return -1
}

func (sm *SymbolicMemory) AllocateArray(length int) *symbolic.Ref {
	id := sm.nextObjectID
	sm.nextObjectID++

	obj := &MemoryObject{
		Type:   symbolic.ArrayType,
		Value:  nil,
		Fields: make(map[int]symbolic.SymbolicExpression),
		Elems:  make(map[int]symbolic.SymbolicExpression),
	}

	for i := 0; i < length; i++ {
		obj.Elems[i] = symbolic.NewIntConstant(0)
	}

	sm.objects[id] = obj
	sm.arrayLengths[id] = length

	return symbolic.NewRef(id, symbolic.ArrayType)
}

func (sm *SymbolicMemory) GetNextObjectID() int {
	return sm.nextObjectID
}

func (sm *SymbolicMemory) AllocateStructWithFields(fieldNames []string) *symbolic.Ref {
	id := sm.nextObjectID
	sm.nextObjectID++

	obj := &MemoryObject{
		Type:   symbolic.StructType,
		Fields: make(map[int]symbolic.SymbolicExpression),
		Elems:  make(map[int]symbolic.SymbolicExpression),
	}

	fieldMap := make(map[string]int)
	for i, name := range fieldNames {
		obj.Fields[i] = symbolic.NewIntConstant(0)
		fieldMap[name] = i
	}
	sm.structFields[id] = fieldMap

	return symbolic.NewRef(id, symbolic.StructType)
}

func (sm *SymbolicMemory) GetFieldIndexByName(ref *symbolic.Ref, fieldName string) int {
	originalID := sm.getOriginalID(ref)
	if fieldMap, exists := sm.structFields[originalID]; exists {
		if index, ok := fieldMap[fieldName]; ok {
			return index
		}
	}
	return -1
}
