package vm

import (
	"bytes"
	"fmt"
	"math"

	"github.com/bosley/boq/internal/code"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/object"
)

// StackSize is an integer defining the size of our stack
const StackSize = 2048

// MaxFrames defines the maximum frames allowed in the VM
const MaxFrames = 1024

// GlobalsSize - The upper limit on the number of global bindings our VM supports
const GlobalsSize = 65536

// True, False, and Null - immutable & unique. No need to create new objects in memory each time we
// need one. Makes comparison easier as well because they always point to same place in memory

// True - Pointer to a Boq object.Boolean with value true
var True = &object.Boolean{Value: true}

// False - Pointer to a Boq object.Boolean of value false
var False = &object.Boolean{Value: false}

// Null - Pointer to a Boq object.Null
var Null = &object.Null{}

// VM defines our Virtual Machine. It holds our constant pool, instructions, a stack, and an integer (index)
// that points to the next free slot in the stack
type VM struct {
	constants     []object.Object
	stack         []object.Object
	sp            int // Stack pointer: always points to the next free slot in the stack. Top of stack is stack[ip-1]
	globals       []object.Object
	frames        []*Frame
	framesIndex   int
	maxFramesUsed int // maximum stack tops used
	pages         []compiler.Page
	imported      *object.Env
	externs       []string
	host          map[string]object.Object
	modules       map[string]object.Object
}

// New initializers and returns a pointer to a VM. It takes bytecode and sets the bytecode's instructions
// and constants to the VM, creates a new stack with StackSize number of elements, and initializes the ip to 0
func New(bytecode *compiler.Bytecode) *VM {
	mainFn := &object.CompiledFunction{
		Instructions: bytecode.Instructions,
		NumLocals:    bytecode.NumLocals,
	}
	mainClosure := &object.Closure{
		Fn:        mainFn,
		Constants: bytecode.Constants,
		Externs:   bytecode.Externs,
	}
	mainFrame := NewFrame(mainClosure, 0)

	frames := make([]*Frame, MaxFrames)
	frames[0] = mainFrame

	return &VM{
		constants:   bytecode.Constants,
		stack:       make([]object.Object, StackSize),
		sp:          bytecode.NumLocals,
		globals:     make([]object.Object, GlobalsSize),
		frames:      frames,
		framesIndex: 1,
		pages:       bytecode.Pages,
		externs:     bytecode.Externs,
	}
}

// NewWithExterns creates a VM that resolves declared extern names from host.
func NewWithExterns(bytecode *compiler.Bytecode, host map[string]object.Object) *VM {
	return NewWithHost(bytecode, host, nil)
}

// NewWithModules creates a VM that resolves native modules from the given table.
func NewWithModules(bytecode *compiler.Bytecode, modules map[string]object.Object) *VM {
	return NewWithHost(bytecode, nil, modules)
}

// NewWithHost creates a VM that resolves externs and native modules.
func NewWithHost(bytecode *compiler.Bytecode, host map[string]object.Object, modules map[string]object.Object) *VM {
	machine := New(bytecode)
	machine.host = host
	machine.modules = modules
	return machine
}

func (vm *VM) currentFrame() *Frame {
	return vm.frames[vm.framesIndex-1]
}

func (vm *VM) pushFrame(f *Frame) {
	vm.frames[vm.framesIndex] = f
	vm.framesIndex++
	vm.maxFramesUsed++
}

func (vm *VM) popFrame() *Frame {
	vm.framesIndex--
	return vm.frames[vm.framesIndex]
}

// LastPoppedStackElement returns last popped element on the top of the stack. We do not explicitly
// set them to nil or remove them when calling pop so it will point to last popped.
func (vm *VM) LastPoppedStackElement() object.Object {
	return vm.stack[vm.sp]
}

// Run runs our VM and starts the fetch-decode-execute cycle
func (vm *VM) Run() error {
	return vm.runFrames(1)
}

func (vm *VM) runFrames(minFrames int) error {
	var ip int
	var ins code.Instructions
	var op code.Opcode

	for vm.framesIndex >= minFrames {
		if vm.currentFrame().ip >= len(vm.currentFrame().Instructions())-1 {
			if vm.framesIndex == minFrames {
				return nil
			}
			return fmt.Errorf("frame ended without return")
		}

		vm.currentFrame().ip++

		ip = vm.currentFrame().ip
		ins = vm.currentFrame().Instructions()
		op = code.Opcode(ins[ip])

		switch op {
		case code.OpConstant:
			constIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2
			constant := vm.currentConstants()[constIndex]
			if integer, ok := constant.(*object.Integer); ok {
				constant = &object.Integer{Value: integer.Value}
			}
			if floatObj, ok := constant.(*object.Float); ok {
				constant = &object.Float{Value: floatObj.Value}
			}
			err := vm.push(constant)
			if err != nil {
				return err
			}

		case code.OpPop:
			vm.pop()

		case code.OpAdd, code.OpSub, code.OpMul, code.OpDiv, code.OpMod:
			err := vm.executeBinaryOperation(op)
			if err != nil {
				return err
			}

		case code.OpTrue:
			err := vm.push(True)
			if err != nil {
				return err
			}

		case code.OpFalse:
			err := vm.push(False)
			if err != nil {
				return err
			}

		case code.OpEqualEqual, code.OpNotEqual, code.OpGreater, code.OpGreaterEqual:
			err := vm.executeComparison(op)
			if err != nil {
				return err
			}

		case code.OpAnd, code.OpOr:
			err := vm.executeLogicalOperator(op)
			if err != nil {
				return err
			}

		case code.OpBang:
			err := vm.executeBangOperator()
			if err != nil {
				return err
			}

		case code.OpMinus:
			err := vm.executeMinusOperator()
			if err != nil {
				return err
			}

		case code.OpPlusPlus, code.OpMinusMinus:
			err := vm.executePostfixOperator(op, ins, ip)
			if err != nil {
				return err
			}

		case code.OpJump:
			pos := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip = pos - 1

		case code.OpJumpNotTruthy:
			pos := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			condition := vm.pop()
			if !isTruthy(condition) {
				vm.currentFrame().ip = pos - 1
			}

		case code.OpJumpNotTruthyCoerce:
			pos := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			condition := vm.pop()
			if !coerceObjToNativeBool(condition) {
				vm.currentFrame().ip = pos - 1
			}

		case code.OpJumpTruthyCoerce:
			pos := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			condition := vm.pop()
			if coerceObjToNativeBool(condition) {
				vm.currentFrame().ip = pos - 1
			}

		case code.OpNull:
			err := vm.push(Null)
			if err != nil {
				return err
			}

		case code.OpSetGlobal:
			globalIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2
			vm.setGlobal(int(globalIndex), vm.pop())

		case code.OpGetGlobal:
			globalIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2

			err := vm.push(unwrapCell(vm.currentGlobals()[globalIndex]))
			if err != nil {
				return err
			}

		case code.OpGetGlobalCell:
			globalIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2

			err := vm.push(vm.ensureGlobalCell(int(globalIndex)))
			if err != nil {
				return err
			}

		case code.OpArray:
			numElements := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2

			array := vm.buildArray(vm.sp-numElements, vm.sp)
			vm.sp = vm.sp - numElements

			err := vm.push(array)
			if err != nil {
				return err
			}

		case code.OpHash:
			numElements := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2

			hash, err := vm.buildHash(vm.sp-numElements, vm.sp)
			if err != nil {
				return err
			}
			vm.sp = vm.sp - numElements

			err = vm.push(hash)
			if err != nil {
				return err
			}

		case code.OpIndex:
			index := vm.pop()
			left := vm.pop()

			err := vm.executeIndexExpr(left, index)
			if err != nil {
				return err
			}

		case code.OpCall:
			numArgs := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++

			err := vm.executeCall(int(numArgs))
			if err != nil {
				return err
			}

		case code.OpReturnValue:
			returnValue := vm.pop()

			frame := vm.popFrame()
			vm.sp = frame.basePointer - 1

			err := vm.push(returnValue)
			if err != nil {
				return err
			}

		case code.OpReturn:
			frame := vm.popFrame()
			vm.sp = frame.basePointer - 1

			err := vm.push(Null)
			if err != nil {
				return err
			}

		case code.OpSetLocal:
			localIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++

			frame := vm.currentFrame()
			vm.setLocal(frame, int(localIndex), vm.pop())

		case code.OpGetLocal:
			localIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++

			frame := vm.currentFrame()

			err := vm.push(unwrapCell(vm.stack[frame.basePointer+int(localIndex)]))
			if err != nil {
				return err
			}

		case code.OpGetLocalCell:
			localIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++

			frame := vm.currentFrame()
			err := vm.push(vm.ensureLocalCell(frame, int(localIndex)))
			if err != nil {
				return err
			}

		case code.OpGetBuiltin:
			builtinIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++

			definition := object.Builtins[builtinIndex]

			err := vm.push(definition.Builtin)
			if err != nil {
				return err
			}

		case code.OpClosure:
			constIndex := code.ReadUint16(ins[ip+1:])
			numFree := code.ReadUint8(ins[ip+3:])
			vm.currentFrame().ip += 3

			err := vm.pushClosure(int(constIndex), int(numFree))
			if err != nil {
				return err
			}

		case code.OpGetFree:
			freeIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++
			currentClosure := vm.currentFrame().closure

			err := vm.push(unwrapCell(currentClosure.Free[freeIndex]))
			if err != nil {
				return err
			}

		case code.OpGetFreeCell:
			freeIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++
			currentClosure := vm.currentFrame().closure

			err := vm.push(vm.ensureFreeCell(currentClosure, int(freeIndex)))
			if err != nil {
				return err
			}

		case code.OpSetFree:
			freeIndex := code.ReadUint8(ins[ip+1:])
			vm.currentFrame().ip++
			currentClosure := vm.currentFrame().closure
			vm.setFree(currentClosure, int(freeIndex), vm.pop())

		case code.OpCurrentClosure:
			currentClosure := vm.currentFrame().closure

			err := vm.push(currentClosure)
			if err != nil {
				return err
			}

		case code.OpMakeEnv:
			numExports := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if err := vm.executeMakeEnv(numExports); err != nil {
				return err
			}

		case code.OpMember:
			if err := vm.executeMember(); err != nil {
				return err
			}

		case code.OpSetMember:
			if err := vm.executeSetMember(); err != nil {
				return err
			}

		case code.OpImport:
			pageIndex := int(code.ReadUint16(ins[ip+1:]))
			vm.currentFrame().ip += 2
			if err := vm.executeImport(pageIndex); err != nil {
				return err
			}

		case code.OpGetExport:
			constIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2
			if err := vm.executeGetExport(int(constIndex)); err != nil {
				return err
			}

		case code.OpGetExtern:
			externIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2
			if err := vm.executeGetExtern(int(externIndex)); err != nil {
				return err
			}

		case code.OpGetModule:
			constIndex := code.ReadUint16(ins[ip+1:])
			vm.currentFrame().ip += 2
			if err := vm.executeGetModule(int(constIndex)); err != nil {
				return err
			}
		}
	}

	return nil
}

func (vm *VM) push(obj object.Object) error {
	if vm.sp >= StackSize {
		return fmt.Errorf("stack overflow")
	}

	vm.stack[vm.sp] = obj
	vm.sp++

	return nil
}

func (vm *VM) pop() object.Object {
	obj := vm.stack[vm.sp-1]
	vm.sp--
	return obj
}

func (vm *VM) executeBinaryOperation(op code.Opcode) error {
	right := vm.pop()
	left := vm.pop()

	leftType := left.Type()
	rightType := right.Type()

	switch {
	case leftType == object.IntegerObj && rightType == object.IntegerObj:
		return vm.executeBinaryIntegerOperation(op, left, right)
	case isNumber(left) && isNumber(right):
		return vm.executeBinaryFloatOperation(op, left, right)
	case leftType == object.StringObj && rightType == object.StringObj:
		return vm.executeBinaryStringOperation(op, left, right)
	case leftType == object.BytesObj && rightType == object.BytesObj:
		return vm.executeBinaryBytesOperation(op, left, right)
	}

	return fmt.Errorf("unsupported types for binary operation: %s %s", leftType, rightType)
}

func (vm *VM) executeBinaryIntegerOperation(op code.Opcode, left, right object.Object) error {
	leftValue := left.(*object.Integer).Value
	rightValue := right.(*object.Integer).Value

	var result int64

	switch op {
	case code.OpAdd:
		result = leftValue + rightValue
	case code.OpSub:
		result = leftValue - rightValue
	case code.OpMul:
		result = leftValue * rightValue
	case code.OpDiv:
		if rightValue == 0 {
			return fmt.Errorf("division by zero")
		}
		result = leftValue / rightValue
	case code.OpMod:
		if rightValue == 0 {
			return fmt.Errorf("modulo by zero")
		}
		result = leftValue % rightValue
	default:
		return fmt.Errorf("unknown integer operator: %d", op)
	}

	return vm.push(&object.Integer{Value: result})
}

func (vm *VM) executeBinaryFloatOperation(op code.Opcode, left, right object.Object) error {
	leftValue := numberAsFloat(left)
	rightValue := numberAsFloat(right)

	var result float64

	switch op {
	case code.OpAdd:
		result = leftValue + rightValue
	case code.OpSub:
		result = leftValue - rightValue
	case code.OpMul:
		result = leftValue * rightValue
	case code.OpDiv:
		if rightValue == 0 {
			return fmt.Errorf("division by zero")
		}
		result = leftValue / rightValue
	case code.OpMod:
		if rightValue == 0 {
			return fmt.Errorf("modulo by zero")
		}
		result = math.Mod(leftValue, rightValue)
	default:
		return fmt.Errorf("unknown float operator: %d", op)
	}

	return vm.push(&object.Float{Value: result})
}

func (vm *VM) executeBinaryStringOperation(op code.Opcode, left, right object.Object) error {
	if op != code.OpAdd {
		return fmt.Errorf("unknown String operator %d", op)
	}

	leftValue := left.(*object.String).Value
	rightValue := right.(*object.String).Value

	return vm.push(&object.String{Value: leftValue + rightValue})
}

func (vm *VM) executeBinaryBytesOperation(op code.Opcode, left, right object.Object) error {
	if op != code.OpAdd {
		return fmt.Errorf("unknown Bytes operator %d", op)
	}

	leftValue := left.(*object.Bytes).Value
	rightValue := right.(*object.Bytes).Value
	out := make([]byte, 0, len(leftValue)+len(rightValue))
	out = append(out, leftValue...)
	out = append(out, rightValue...)
	return vm.push(&object.Bytes{Value: out})
}

func (vm *VM) executeComparison(op code.Opcode) error {
	right := vm.pop()
	left := vm.pop()

	if left.Type() == object.IntegerObj && right.Type() == object.IntegerObj {
		return vm.executeIntegerComparison(op, left, right)
	}

	if isNumber(left) && isNumber(right) {
		return vm.executeFloatComparison(op, left, right)
	}

	switch op {
	case code.OpEqualEqual:
		if right.Type() == object.StringObj && left.Type() == object.StringObj {
			return vm.push(nativeBoolToBooleanObj(right.Inspect() == left.Inspect()))
		}
		if right.Type() == object.BytesObj && left.Type() == object.BytesObj {
			return vm.push(nativeBoolToBooleanObj(bytes.Equal(left.(*object.Bytes).Value, right.(*object.Bytes).Value)))
		}
		return vm.push(nativeBoolToBooleanObj(right == left))
	case code.OpNotEqual:
		if right.Type() == object.StringObj && left.Type() == object.StringObj {
			return vm.push(nativeBoolToBooleanObj(right.Inspect() != left.Inspect()))
		}
		if right.Type() == object.BytesObj && left.Type() == object.BytesObj {
			return vm.push(nativeBoolToBooleanObj(!bytes.Equal(left.(*object.Bytes).Value, right.(*object.Bytes).Value)))
		}
		return vm.push(nativeBoolToBooleanObj(right != left))
	default:
		return fmt.Errorf("unknown operator: %d (%s %s)", op, left.Type(), right.Type())
	}
}

func (vm *VM) executeLogicalOperator(op code.Opcode) error {
	right := vm.pop()
	left := vm.pop()

	var result bool

	if op == code.OpAnd {
		result = coerceObjToNativeBool(left) && coerceObjToNativeBool(right)
	} else if op == code.OpOr {
		result = coerceObjToNativeBool(left) || coerceObjToNativeBool(right)
	}

	return vm.push(nativeBoolToBooleanObj(result))
}

func (vm *VM) executeIntegerComparison(op code.Opcode, left, right object.Object) error {
	leftValue := left.(*object.Integer).Value
	rightValue := right.(*object.Integer).Value

	switch op {
	case code.OpEqualEqual:
		return vm.push(nativeBoolToBooleanObj(rightValue == leftValue))
	case code.OpNotEqual:
		return vm.push(nativeBoolToBooleanObj(rightValue != leftValue))
	case code.OpGreater:
		return vm.push(nativeBoolToBooleanObj(leftValue > rightValue))
	case code.OpGreaterEqual:
		return vm.push(nativeBoolToBooleanObj(leftValue >= rightValue))
	default:
		return fmt.Errorf("unknown operator: %d", op)
	}
}

func (vm *VM) executeFloatComparison(op code.Opcode, left, right object.Object) error {
	leftValue := numberAsFloat(left)
	rightValue := numberAsFloat(right)

	switch op {
	case code.OpEqualEqual:
		return vm.push(nativeBoolToBooleanObj(rightValue == leftValue))
	case code.OpNotEqual:
		return vm.push(nativeBoolToBooleanObj(rightValue != leftValue))
	case code.OpGreater:
		return vm.push(nativeBoolToBooleanObj(leftValue > rightValue))
	case code.OpGreaterEqual:
		return vm.push(nativeBoolToBooleanObj(leftValue >= rightValue))
	default:
		return fmt.Errorf("unknown operator: %d", op)
	}
}

func isNumber(obj object.Object) bool {
	t := obj.Type()
	return t == object.IntegerObj || t == object.FloatObj
}

func numberAsFloat(obj object.Object) float64 {
	switch n := obj.(type) {
	case *object.Integer:
		return float64(n.Value)
	case *object.Float:
		return n.Value
	default:
		return 0
	}
}

func nativeBoolToBooleanObj(input bool) *object.Boolean {
	if input {
		return True
	}
	return False
}

// Coerce our different object types to booleans for truthy/falsey values
func coerceObjToNativeBool(o object.Object) bool {
	if rv, ok := o.(*object.ReturnValue); ok {
		o = rv.Value
	}

	switch obj := o.(type) {
	case *object.Boolean:
		return obj.Value
	case *object.String:
		return obj.Value != ""
	case *object.Null:
		return false
	case *object.Integer:
		return obj.Value != 0
	case *object.Float:
		return obj.Value != 0
	case *object.Array:
		return len(obj.Elements) > 0
	case *object.Hash:
		return len(obj.Pairs) > 0
	case *object.Bytes:
		return len(obj.Value) > 0
	default:
		return true
	}
}

func (vm *VM) executeBangOperator() error {
	operand := vm.pop()

	switch operand {
	case True:
		return vm.push(False)
	case False:
		return vm.push(True)
	case Null:
		return vm.push(True)
	default:
		return vm.push(False)
	}
}

func (vm *VM) executeMinusOperator() error {
	operand := vm.pop()

	switch value := operand.(type) {
	case *object.Integer:
		return vm.push(&object.Integer{Value: -value.Value})
	case *object.Float:
		return vm.push(&object.Float{Value: -value.Value})
	default:
		return fmt.Errorf("unsupported type for negation: %s", operand.Type())
	}
}

func (vm *VM) executePostfixOperator(op code.Opcode, ins code.Instructions, ip int) error {
	operand := vm.pop()

	switch number := operand.(type) {
	case *object.Integer:
		oldValue := number.Value
		if op == code.OpPlusPlus {
			number.Value++
		} else {
			number.Value--
		}
		if err := vm.writePostfixBinding(ins, ip, number); err != nil {
			return err
		}
		return vm.push(&object.Integer{Value: oldValue})
	case *object.Float:
		oldValue := number.Value
		if op == code.OpPlusPlus {
			number.Value++
		} else {
			number.Value--
		}
		if err := vm.writePostfixBinding(ins, ip, number); err != nil {
			return err
		}
		return vm.push(&object.Float{Value: oldValue})
	default:
		return fmt.Errorf("invalid left-hand side expression in postfix operation: %s", operand.Type())
	}
}

func (vm *VM) writePostfixBinding(ins code.Instructions, ip int, value object.Object) error {
	if ip >= 3 && code.Opcode(ins[ip-3]) == code.OpGetGlobal {
		globalIndex := code.ReadUint16(ins[ip-2:])
		vm.setGlobal(int(globalIndex), value)
		return nil
	}

	if ip >= 2 && code.Opcode(ins[ip-2]) == code.OpGetLocal {
		localIndex := code.ReadUint8(ins[ip-1:])
		vm.setLocal(vm.currentFrame(), int(localIndex), value)
		return nil
	}

	if ip >= 2 && code.Opcode(ins[ip-2]) == code.OpGetFree {
		freeIndex := code.ReadUint8(ins[ip-1:])
		vm.setFree(vm.currentFrame().closure, int(freeIndex), value)
		return nil
	}

	return fmt.Errorf("invalid left-hand side expression in postfix operation")
}

func (vm *VM) buildArray(startIndex, endIndex int) object.Object {
	elements := make([]object.Object, endIndex-startIndex)

	for i := startIndex; i < endIndex; i++ {
		elements[i-startIndex] = vm.stack[i]
	}

	return &object.Array{Elements: elements}
}

func (vm *VM) buildHash(startIndex, endIndex int) (object.Object, error) {
	hashedPairs := make(map[object.HashKey]object.HashPair)

	for i := startIndex; i < endIndex; i += 2 {
		key := vm.stack[i]
		value := vm.stack[i+1]

		pair := object.HashPair{
			Key:   key,
			Value: value,
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return nil, fmt.Errorf("unusable as a hash key: %s", key.Type())
		}

		hashedPairs[hashKey.HashKey()] = pair
	}

	return &object.Hash{Pairs: hashedPairs}, nil
}

func (vm *VM) executeIndexExpr(left, index object.Object) error {
	switch {
	case left.Type() == object.ArrayObj && index.Type() == object.IntegerObj:
		return vm.executeArrayIndex(left, index)
	case left.Type() == object.BytesObj && index.Type() == object.IntegerObj:
		return vm.executeBytesIndex(left, index)
	case left.Type() == object.HashObj:
		return vm.executeHashIndex(left, index)
	default:
		return fmt.Errorf("index operator not supported: %s", left.Type())
	}
}

func (vm *VM) executeBytesIndex(payload, index object.Object) error {
	bytesObject := payload.(*object.Bytes)
	i := index.(*object.Integer).Value
	max := int64(len(bytesObject.Value) - 1)
	if i < 0 || i > max {
		return vm.push(Null)
	}
	return vm.push(&object.Integer{Value: int64(bytesObject.Value[i])})
}

func (vm *VM) executeArrayIndex(array, index object.Object) error {
	arrayObject := array.(*object.Array)
	i := index.(*object.Integer).Value
	max := int64(len(arrayObject.Elements) - 1)

	if i < 0 || i > max {
		return vm.push(Null)
	}

	return vm.push(arrayObject.Elements[i])
}

func (vm *VM) executeHashIndex(hash, index object.Object) error {
	hashObject := hash.(*object.Hash)

	key, ok := index.(object.Hashable)
	if !ok {
		return fmt.Errorf("unusable as a hash key: %s", index.Type())
	}

	pair, ok := hashObject.Pairs[key.HashKey()]
	if !ok {
		return vm.push(Null)
	}

	return vm.push(pair.Value)
}

func (vm *VM) executeCall(numArgs int) error {
	callee := vm.stack[vm.sp-1-numArgs]
	switch callee := callee.(type) {
	case *object.Closure:
		return vm.callClosure(callee, numArgs)
	case *object.Builtin:
		return vm.callBuiltin(callee, numArgs)
	case *object.HostFunction:
		return vm.callHostFunction(callee, numArgs)
	default:
		return fmt.Errorf("calling non-function and non-builtin")
	}
}

func (vm *VM) callClosure(cl *object.Closure, numArgs int) error {
	if numArgs != cl.Fn.NumParameters {
		return fmt.Errorf("wrong number of arguments. Expected: %d. Got: %d", cl.Fn.NumParameters, numArgs)
	}
	basePointer := vm.sp - numArgs
	if vm.framesIndex < vm.maxFramesUsed {
		vm.frames[vm.framesIndex].basePointer = basePointer
		vm.frames[vm.framesIndex].ip = -1
		vm.frames[vm.framesIndex].closure = cl
		vm.framesIndex++
		vm.sp = vm.sp - numArgs + cl.Fn.NumLocals
	} else {
		frame := NewFrame(cl, basePointer)
		vm.pushFrame(frame)
		vm.sp = frame.basePointer + cl.Fn.NumLocals
	}

	for i := 0; i < numArgs; i++ {
		vm.stack[basePointer+i] = wrapCell(vm.stack[basePointer+i])
	}

	return nil
}

func (vm *VM) pushClosure(constIndex int, numFree int) error {
	constant := vm.currentConstants()[constIndex]

	function, ok := constant.(*object.CompiledFunction)
	if !ok {
		return fmt.Errorf("not a function: %+v", constant)
	}

	free := make([]object.Object, numFree)

	for i := 0; i < numFree; i++ {
		free[i] = vm.stack[vm.sp-numFree+i]
	}

	vm.sp = vm.sp - numFree
	closure := &object.Closure{
		Fn:        function,
		Free:      free,
		Globals:   vm.currentGlobals(),
		Constants: vm.currentConstants(),
		Externs:   vm.currentExterns(),
	}

	return vm.push(closure)
}

func (vm *VM) callBuiltin(builtin *object.Builtin, numArgs int) error {
	args := vm.stack[vm.sp-numArgs : vm.sp]
	result := builtin.Fn(args...)
	vm.sp = vm.sp - numArgs - 1

	if err := haltIfError(result); err != nil {
		return err
	}
	if result != nil {
		vm.push(result)
	} else {
		vm.push(Null)
	}

	return nil
}

func (vm *VM) callHostFunction(fn *object.HostFunction, numArgs int) error {
	args := vm.stack[vm.sp-numArgs : vm.sp]
	result := fn.Fn(args...)
	vm.sp = vm.sp - numArgs - 1

	if err := haltIfError(result); err != nil {
		return err
	}
	if result != nil {
		vm.push(result)
	} else {
		vm.push(Null)
	}

	return nil
}

func haltIfError(result object.Object) error {
	if errObj, ok := result.(*object.Error); ok {
		return fmt.Errorf("%s", errObj.Message)
	}
	return nil
}

func (vm *VM) executeGetExtern(index int) error {
	externs := vm.currentExterns()
	if index < 0 || index >= len(externs) {
		return fmt.Errorf("unknown extern %d", index)
	}
	name := externs[index]
	if vm.host == nil {
		return fmt.Errorf("unresolved extern %s", name)
	}
	val, ok := vm.host[name]
	if !ok {
		return fmt.Errorf("unresolved extern %s", name)
	}
	return vm.push(val)
}

func (vm *VM) executeGetModule(constIndex int) error {
	nameObj := vm.currentConstants()[constIndex]
	name, ok := nameObj.(*object.String)
	if !ok {
		return fmt.Errorf("module name must be a string")
	}
	if vm.modules == nil {
		return fmt.Errorf("unresolved module %s", name.Value)
	}
	val, found := vm.modules[name.Value]
	if !found {
		return fmt.Errorf("unresolved module %s", name.Value)
	}
	return vm.push(val)
}

func unwrapCell(obj object.Object) object.Object {
	if cell, ok := obj.(*object.Cell); ok {
		return cell.Value
	}
	return obj
}

func wrapCell(obj object.Object) *object.Cell {
	if cell, ok := obj.(*object.Cell); ok {
		return cell
	}
	return &object.Cell{Value: obj}
}

func setCellValue(slot *object.Object, val object.Object) {
	if cell, ok := (*slot).(*object.Cell); ok {
		cell.Value = val
		return
	}
	*slot = &object.Cell{Value: val}
}

func ensureCell(slot *object.Object) *object.Cell {
	cell := wrapCell(*slot)
	*slot = cell
	return cell
}

func (vm *VM) currentGlobals() []object.Object {
	if cl := vm.currentFrame().closure; cl != nil && cl.Globals != nil {
		return cl.Globals
	}
	return vm.globals
}

func (vm *VM) currentConstants() []object.Object {
	if cl := vm.currentFrame().closure; cl != nil && cl.Constants != nil {
		return cl.Constants
	}
	return vm.constants
}

func (vm *VM) currentExterns() []string {
	if cl := vm.currentFrame().closure; cl != nil && cl.Externs != nil {
		return cl.Externs
	}
	return vm.externs
}

func (vm *VM) currentPages() []compiler.Page {
	return vm.pages
}

func (vm *VM) setGlobal(index int, val object.Object) {
	globals := vm.currentGlobals()
	setCellValue(&globals[index], val)
}

func (vm *VM) ensureGlobalCell(index int) *object.Cell {
	globals := vm.currentGlobals()
	return ensureCell(&globals[index])
}

func (vm *VM) executeMakeEnv(numExports int) error {
	cells := make(map[string]*object.Cell, numExports)
	constants := make(map[string]bool, numExports)

	for i := 0; i < numExports; i++ {
		flag := vm.pop()
		cellObj := vm.pop()
		nameObj := vm.pop()

		name, ok := nameObj.(*object.String)
		if !ok {
			return fmt.Errorf("env export name must be a string")
		}
		cell, ok := cellObj.(*object.Cell)
		if !ok {
			return fmt.Errorf("env export %s is not a live binding", name.Value)
		}
		cells[name.Value] = cell
		if flag == True {
			constants[name.Value] = true
		}
	}

	return vm.push(object.NewEnvFromCells(cells, constants))
}

func (vm *VM) executeMember() error {
	nameObj := vm.pop()
	left := vm.pop()

	name, ok := nameObj.(*object.String)
	if !ok {
		return fmt.Errorf("member name must be a string")
	}

	getter, ok := left.(object.MemberGetter)
	if !ok {
		return fmt.Errorf("member access not supported on %s", left.Type())
	}

	val, err := getter.GetMember(name.Value)
	if err != nil {
		return err
	}
	return vm.push(val)
}

func (vm *VM) executeSetMember() error {
	val := vm.pop()
	nameObj := vm.pop()
	left := vm.pop()

	name, ok := nameObj.(*object.String)
	if !ok {
		return fmt.Errorf("member name must be a string")
	}

	envObj, ok := left.(*object.Env)
	if !ok {
		return fmt.Errorf("member assignment not supported on %s", left.Type())
	}

	if err := envObj.SetMember(name.Value, val); err != nil {
		return err
	}
	return vm.push(val)
}

func (vm *VM) executeImport(pageIndex int) error {
	pages := vm.currentPages()
	if pageIndex < 0 || pageIndex >= len(pages) {
		return fmt.Errorf("unknown import page %d", pageIndex)
	}

	page := pages[pageIndex]
	globals := make([]object.Object, GlobalsSize)
	fn := &object.CompiledFunction{
		Instructions: page.Instructions,
		NumLocals:    page.NumLocals,
	}

	pageConstants := page.Constants
	if pageConstants == nil {
		pageConstants = vm.currentConstants()
	}
	pageExterns := page.Externs
	if pageExterns == nil {
		pageExterns = vm.currentExterns()
	}

	savedPages := vm.pages
	if page.Kind == compiler.KindLibrary {
		vm.pages = page.Pages
	}

	cl := &object.Closure{
		Fn:        fn,
		Globals:   globals,
		Constants: pageConstants,
		Externs:   pageExterns,
	}

	basePointer := vm.sp
	frame := NewFrame(cl, basePointer)
	vm.pushFrame(frame)
	vm.sp = basePointer + page.NumLocals

	err := vm.runFrames(vm.framesIndex)
	vm.pages = savedPages
	if err != nil {
		return err
	}

	cells := make(map[string]*object.Cell, len(page.Exports))
	constants := make(map[string]bool, len(page.Exports))
	for _, exp := range page.Exports {
		cells[exp.Name] = ensureCell(&globals[exp.Index])
		if exp.Constant {
			constants[exp.Name] = true
		}
	}
	vm.imported = object.NewEnvFromCells(cells, constants)

	vm.popFrame()
	vm.sp = basePointer
	return nil
}

func (vm *VM) executeGetExport(constIndex int) error {
	if vm.imported == nil {
		return fmt.Errorf("no import exports available")
	}
	nameObj := vm.currentConstants()[constIndex]
	name, ok := nameObj.(*object.String)
	if !ok {
		return fmt.Errorf("export name must be a string")
	}
	val, err := vm.imported.GetMember(name.Value)
	if err != nil {
		return err
	}
	return vm.push(val)
}

func (vm *VM) setLocal(frame *Frame, index int, val object.Object) {
	setCellValue(&vm.stack[frame.basePointer+index], val)
}

func (vm *VM) ensureLocalCell(frame *Frame, index int) *object.Cell {
	return ensureCell(&vm.stack[frame.basePointer+index])
}

func (vm *VM) setFree(cl *object.Closure, index int, val object.Object) {
	setCellValue(&cl.Free[index], val)
}

func (vm *VM) ensureFreeCell(cl *object.Closure, index int) *object.Cell {
	return ensureCell(&cl.Free[index])
}

func isTruthy(obj object.Object) bool {
	switch obj := obj.(type) {
	case *object.Boolean:
		return obj.Value
	case *object.Null:
		return false
	default:
		return true
	}
}

// NewWithGlobalsState creates a new VM with a compiler's bytecode, sets the VMs globals
// and returns a pointer to the VM (used in REPL)
func NewWithGlobalsState(bytecode *compiler.Bytecode, s []object.Object) *VM {
	vm := New(bytecode)
	vm.globals = s
	return vm
}

// SetExterns attaches a host table used to resolve declared extern names.
func (vm *VM) SetExterns(host map[string]object.Object) {
	vm.host = host
}

// SetModules attaches native module environments used by `use`.
func (vm *VM) SetModules(modules map[string]object.Object) {
	vm.modules = modules
}
