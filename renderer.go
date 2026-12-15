package mustache

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"

	"github.com/itsmontoya/mustache/internal/data"
	"github.com/itsmontoya/mustache/internal/syntax"
)

// Renderer resolves template keys through a Marshaler provider or cached reflection.
type Renderer struct {
	t     *syntax.Template
	a     Marshaler
	value data.Value
	cache *data.Cache
	// scalarMap keeps typed adapters off the interface-valued scalar lookup path.
	scalarMap interface{}
	parents   []contextFrame

	buf        *bytes.Buffer
	state      renderState
	forEachSet bool
}

func (r *Renderer) render(get func(string) interface{}) (err error) {
	return r.renderWithParents(get, r.parents)
}

func (r *Renderer) renderWithParents(get func(string) interface{}, parents []contextFrame) (err error) {
	for i := range r.t.Tokens {
		tkn := &r.t.Tokens[i]
		switch tkn.Kind {
		case syntax.KindText:
			r.writeText(r.t.Source[tkn.Start:tkn.End])
		case syntax.KindValue:
			err = r.processValue(tkn, get, parents)
		case syntax.KindSection:
			err = r.processSection(tkn, get, parents)
		case syntax.KindInvertedSection:
			err = r.processInvertedSection(tkn, get, parents)
		case syntax.KindPartial:
			err = r.processPartial(tkn, get, parents)
		case syntax.KindBlock:
			err = r.processBlock(tkn, parents)
		case syntax.KindParent:
			err = r.processParent(tkn, get, parents)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) writeText(text []byte) {
	if r.state.indent == "" {
		r.buf.Write(text)
		return
	}

	r.writeIndentedText(text)
}

func (r *Renderer) writeIndentedText(text []byte) {
	for len(text) > 0 {
		if *r.state.lineStart {
			r.buf.WriteString(r.state.indent)
		}

		nl := bytes.IndexByte(text, '\n')
		if nl < 0 {
			r.buf.Write(text)
			*r.state.lineStart = false
			return
		}

		r.buf.Write(text[:nl+1])
		*r.state.lineStart = true
		text = text[nl+1:]
	}
}

func (r *Renderer) emitLineIndent() {
	if r.state.indent != "" && *r.state.lineStart {
		r.buf.WriteString(r.state.indent)
		*r.state.lineStart = false
	}
}

func (r *Renderer) renderValue(v data.Value) (err error) {
	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		a, valid := v.Interface().(Marshaler)
		if !valid {
			return ErrUnsupportedType
		}
		r.a = a
		r.forEachSet = false
		r.scalarMap = nil
		r.value = data.Value{}
		return a.MarshalMustache(r)
	}
	// Clear callback state when a list switches back to reflected items.
	if r.a != nil {
		r.a = nil
		r.forEachSet = false
		r.scalarMap = nil
	}

	if v.Kind() == reflect.Func {
		if _, supported := classifyLambda(v.Interface()); !supported {
			return ErrUnsupportedType
		}

		r.value = v
		return r.render(nil)
	}

	if _, ok = v.Empty(); !ok {
		return ErrUnsupportedType
	}

	r.value = v
	return r.render(nil)
}

func (r *Renderer) processValue(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (err error) {
	r.emitLineIndent()
	if get == nil {
		if !tkn.Path && r.value.Kind() == reflect.Map {
			return r.processMapValue(tkn, parents)
		}

		if tkn.Key == "." {
			return r.writeReflected(tkn, r.value, parents)
		}

		if len(parents) == 0 {
			return r.writeReflected(tkn, r.value.LookupResolved(tkn.Key), parents)
		}

		return r.writeReflected(tkn, r.lookupReflected(tkn.Key, parents), parents)
	}

	switch m := r.scalarMap.(type) {
	case StringMap:
		val, ok := m[tkn.Key]
		if ok || tkn.Key == "." || len(parents) == 0 {
			r.writeString(val, tkn.Escape)
			return nil
		}

		return r.writeReflected(tkn, r.lookupFallback(tkn.Key, parents), parents)
	case BytesMap:
		val, ok := m[tkn.Key]
		if ok || tkn.Key == "." || len(parents) == 0 {
			r.writeBytes(val, tkn.Escape)
			return nil
		}

		return r.writeReflected(tkn, r.lookupFallback(tkn.Key, parents), parents)
	}

	if val := get(tkn.Key); val != nil {
		return r.writeValue(tkn, val, parents)
	}

	if tkn.Key == "." || (!tkn.Path && len(parents) == 0) {
		return nil
	}

	return r.processProviderMiss(tkn, get, parents)
}

func (r *Renderer) processMapValue(tkn *syntax.Token, parents []contextFrame) (err error) {
	switch m := r.value.Interface().(type) {
	case map[string]interface{}:
		val, ok := m[tkn.Key]
		if ok || len(parents) == 0 {
			return r.writeValue(tkn, val, parents)
		}

		return r.writeReflected(tkn, r.lookupParentValue(tkn.Key, parents), parents)
	case map[string]string:
		val, ok := m[tkn.Key]
		if ok || len(parents) == 0 {
			r.writeString(val, tkn.Escape)
			return nil
		}

		return r.writeReflected(tkn, r.lookupParentValue(tkn.Key, parents), parents)
	case map[string][]byte:
		val, ok := m[tkn.Key]
		if ok || len(parents) == 0 {
			r.writeBytes(val, tkn.Escape)
			return nil
		}

		return r.writeReflected(tkn, r.lookupParentValue(tkn.Key, parents), parents)
	}

	v, found := r.value.LookupKey(tkn.Key)
	if !found && len(parents) > 0 {
		v = r.lookupParentValue(tkn.Key, parents)
	}

	return r.writeReflected(tkn, v, parents)
}

func (r *Renderer) processProviderMiss(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (err error) {
	v, found := r.lookupProviderMiss(tkn.Key, get, parents)
	if !found {
		return nil
	}

	return r.writeReflected(tkn, v, parents)
}

func (r *Renderer) lookupProviderMiss(key string, get func(string) interface{}, parents []contextFrame) (out data.Value, found bool) {
	if first, rest, dotted := strings.Cut(key, "."); dotted {
		if val, ok := r.lookupProviderKey(first, get); ok {
			out, _ = r.resolvePath(r.cache.MakeValue(val), rest)
			return out, true
		}

		if len(parents) > 0 {
			return r.lookupDottedParent(first, rest, parents), true
		}

		return out, false
	}

	if m, ok := r.a.(InterfaceMap); ok {
		if _, present := m[key]; present {
			return out, false
		}
	}

	return r.lookupParentValue(key, parents), true
}

func (r *Renderer) lookupFallback(key string, parents []contextFrame) (out data.Value) {
	if first, rest, dotted := strings.Cut(key, "."); dotted {
		switch m := r.scalarMap.(type) {
		case StringMap:
			if _, ok := m[first]; ok {
				return out
			}
		case BytesMap:
			if _, ok := m[first]; ok {
				return out
			}
		}

		return r.lookupDottedParent(first, rest, parents)
	}

	return r.lookupParentValue(key, parents)
}

func (r *Renderer) writeValue(tkn *syntax.Token, value interface{}, parents []contextFrame) (err error) {
	if s, ok := value.(string); ok {
		r.writeString(s, tkn.Escape)

		return nil
	}

	// Keep built-in provider scalars on the allocation-free formatting path.
	b, ok, invalid := getValueBytes(value, r.buf.AvailableBuffer())
	if invalid {
		if handled, lambdaErr := r.writeInterpolationLambda(tkn, value, parents); handled {
			return lambdaErr
		}

		return r.writeReflected(tkn, r.cache.MakeValue(value), parents)
	}

	if !ok {
		return nil
	}

	r.writeBytes(b, tkn.Escape)
	return nil
}

func (r *Renderer) writeReflected(tkn *syntax.Token, v data.Value, parents []contextFrame) (err error) {
	var ok bool
	if v, ok = v.Indirect(); !ok || v.Provider() {
		return ErrUnsupportedType
	}

	if v.Kind() == reflect.Func {
		if handled, lambdaErr := r.writeInterpolationLambda(tkn, v.Interface(), parents); handled {
			return lambdaErr
		}

		return ErrUnsupportedType
	}

	if s, found := v.String(); found {
		r.writeString(s, tkn.Escape)

		return nil
	}

	var b []byte
	if b, ok = v.Append(r.buf.AvailableBuffer()); !ok {
		return ErrUnsupportedType
	}

	r.writeBytes(b, tkn.Escape)
	return nil
}

func (r *Renderer) writeInterpolationLambda(tkn *syntax.Token, value interface{}, parents []contextFrame) (handled bool, err error) {
	var (
		src   string
		any   interface{}
		isAny bool
	)

	switch fn := value.(type) {
	case func() string:
		if fn == nil {
			return true, nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return true, err
		}

		src = fn()
	case func() (string, error):
		if fn == nil {
			return true, nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return true, err
		}

		if src, err = fn(); err != nil {
			return true, err
		}
	case func() interface{}:
		if fn == nil {
			return true, nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return true, err
		}

		any = fn()
		isAny = true
	case func() (interface{}, error):
		if fn == nil {
			return true, nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return true, err
		}

		if any, err = fn(); err != nil {
			return true, err
		}

		isAny = true
	default:
		return false, nil
	}

	if isAny {
		return true, r.writeInterpolationAny(tkn, any, parents)
	}

	return true, r.renderInterpolationTemplate(tkn, []byte(src), parents)
}

func (r *Renderer) writeInterpolationAny(tkn *syntax.Token, val interface{}, parents []contextFrame) (err error) {
	if val == nil {
		return nil
	}

	switch v := val.(type) {
	case string:
		return r.renderInterpolationTemplate(tkn, []byte(v), parents)
	case []byte:
		return r.renderInterpolationTemplate(tkn, v, parents)
	}

	if b, ok, invalid := getValueBytes(val, r.buf.AvailableBuffer()); !invalid {
		if !ok {
			return nil
		}

		r.writeBytes(b, tkn.Escape)
		return nil
	}

	v, ok := r.cache.MakeValue(val).Indirect()
	if !ok || v.Provider() {
		return ErrUnsupportedType
	}

	if v.Kind() == reflect.Invalid {
		return nil
	}

	if s, found := v.String(); found {
		return r.renderInterpolationTemplate(tkn, []byte(s), parents)
	}

	var b []byte
	if b, ok = v.Append(r.buf.AvailableBuffer()); !ok {
		return ErrUnsupportedType
	}

	if v.Kind() == reflect.Slice {
		return r.renderInterpolationTemplate(tkn, b, parents)
	}

	r.writeBytes(b, tkn.Escape)
	return nil
}

func (r *Renderer) renderInterpolationTemplate(tkn *syntax.Token, source []byte, parents []contextFrame) (err error) {
	if len(source) == 0 {
		return nil
	}

	partials, baseDir, pool := templatePartialSettings(r.state.tmpl)
	var tmpl syntax.Template
	if tmpl, err = syntax.ParseWithDelimiters(source, "", "", partials, baseDir); err != nil {
		return wrapSyntaxError(err)
	}

	lbuf := pool.Get()
	defer pool.Put(lbuf)

	next := r.state
	next.indent = ""
	next.lineStart = nil
	next.partialDepth++
	if err = r.renderToBuffer(&tmpl, lbuf, parents, next); err != nil {
		return err
	}

	r.writeBytes(lbuf.Bytes(), tkn.Escape)
	return nil
}

func (r *Renderer) renderToBuffer(t *syntax.Template, buf *bytes.Buffer, parents []contextFrame, state renderState) (err error) {
	if r.a != nil {
		return render(t, r.a, buf, r.cache, parents, state)
	}

	return renderReflected(t, r.value, buf, r.cache, parents, state)
}

func (r *Renderer) checkLambdaDepth() (err error) {
	if r.state.partialDepth >= maxPartialDepth {
		return fmt.Errorf("render lambda: max recursion depth (%d) exceeded: %w", maxPartialDepth, ErrInvalidSyntax)
	}

	return nil
}

func (r *Renderer) writeString(s string, escape bool) {
	switch escape {
	case true:
		writeEscaped(r.buf, s)
	default:
		r.buf.WriteString(s)
	}
}

func (r *Renderer) writeBytes(b []byte, escape bool) {
	switch escape {
	case true:
		writeEscaped(r.buf, b)
	default:
		r.buf.Write(b)
	}
}

func (r *Renderer) lookup(key string, get func(string) interface{}, parents []contextFrame) (out data.Value, err error) {
	if key == "." {
		if get != nil {
			return r.cache.MakeValue(r.a), nil
		}

		return r.value, nil
	}

	if get != nil {
		return r.lookupProvider(key, get, parents), nil
	}

	if len(parents) == 0 && r.value.Kind() != reflect.Struct && r.value.Kind() != reflect.Map {
		return out, ErrUnsupportedType
	}

	return r.lookupReflected(key, parents), nil
}

func (r *Renderer) lookupProvider(key string, get func(string) interface{}, parents []contextFrame) (out data.Value) {
	if first, rest, dotted := strings.Cut(key, "."); dotted {
		if val, found := r.lookupProviderKey(first, get); found {
			out, _ = r.resolvePath(r.cache.MakeValue(val), rest)
			return out
		}

		if len(parents) > 0 {
			return r.lookupDottedParent(first, rest, parents)
		}

		return out
	}

	if val, found := r.lookupProviderKey(key, get); found {
		return r.cache.MakeValue(val)
	}

	if len(parents) > 0 {
		return r.lookupParentValue(key, parents)
	}

	return out
}

func (r *Renderer) lookupProviderKey(key string, get func(string) interface{}) (val interface{}, found bool) {
	switch m := r.scalarMap.(type) {
	case StringMap:
		if _, ok := m[key]; ok {
			return get(key), true
		}

		return nil, false
	case BytesMap:
		v, ok := m[key]
		return v, ok
	}

	if m, ok := r.a.(InterfaceMap); ok {
		val, found = m[key]
		return val, found
	}

	val = get(key)
	return val, val != nil
}

func (r *Renderer) lookupReflected(key string, parents []contextFrame) (out data.Value) {
	if first, rest, dotted := strings.Cut(key, "."); dotted {
		return r.lookupDotted(first, rest, parents)
	}

	var found bool
	if out, found = r.value.LookupKey(key); found {
		return out
	}

	if len(parents) > 0 {
		return r.lookupParentValue(key, parents)
	}

	return out
}

func (r *Renderer) lookupDotted(first, rest string, parents []contextFrame) (out data.Value) {
	val, found := r.value.LookupKey(first)
	if !found && len(parents) > 0 {
		val, found = r.lookupParentFound(first, parents)
	}

	if !found {
		return out
	}

	out, _ = r.resolvePath(val, rest)
	return out
}

func (r *Renderer) lookupDottedParent(first, rest string, parents []contextFrame) (out data.Value) {
	val, found := r.lookupParentFound(first, parents)
	if !found {
		return out
	}

	out, _ = r.resolvePath(val, rest)
	return out
}

func (r *Renderer) lookupParentValue(key string, parents []contextFrame) (out data.Value) {
	out, _ = r.lookupParentFound(key, parents)
	return out
}

func (r *Renderer) lookupParentFound(key string, parents []contextFrame) (out data.Value, found bool) {
	for i := len(parents) - 1; i >= 0; i-- {
		if out, found = r.lookupFrame(parents[i], key); found {
			return out, true
		}
	}

	return out, false
}

func (r *Renderer) lookupFrame(frame contextFrame, key string) (out data.Value, found bool) {
	if frame.a == nil {
		return frame.value.LookupKey(key)
	}

	return r.lookupMarshalerKey(frame.a, key)
}

func (r *Renderer) lookupMarshalerKey(a Marshaler, key string) (out data.Value, found bool) {
	switch m := a.(type) {
	case InterfaceMap:
		val, ok := m[key]
		if !ok {
			return out, false
		}

		return r.cache.MakeValue(val), true
	case StringMap:
		if _, ok := m[key]; !ok {
			return out, false
		}

		return r.cache.MakeValue(m.Get(key)), true
	case BytesMap:
		val, ok := m[key]
		if !ok {
			return out, false
		}

		return r.cache.MakeValue(val), true
	case Value:
		return out, false
	default:
		if val, ok := probeMarshaler(a, key); ok {
			return r.cache.MakeValue(val), true
		}

		return out, false
	}
}

func (r *Renderer) resolvePath(v data.Value, path string) (out data.Value, found bool) {
	cur := v
	for {
		var ok bool
		if cur, ok = cur.Indirect(); !ok {
			return data.Value{}, false
		}

		seg, next, more := strings.Cut(path, ".")
		switch cur.Provider() {
		case true:
			a, valid := cur.Interface().(Marshaler)
			if !valid {
				return data.Value{}, false
			}

			if cur, found = r.lookupMarshalerKey(a, seg); !found {
				return data.Value{}, false
			}
		default:
			if cur, found = cur.LookupKey(seg); !found {
				return data.Value{}, false
			}
		}

		if !more {
			return cur, true
		}

		path = next
	}
}

func (r *Renderer) processSection(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (err error) {
	if !tkn.Standalone {
		r.emitLineIndent()
	}

	var v data.Value
	if v, err = r.lookup(tkn.Key, get, parents); err != nil {
		return err
	}

	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		if err = r.renderChild(tkn.Template, v, parents); err != nil {
			return err
		}

		r.finishSectionLine(tkn, true)
		return nil
	}

	if v.Kind() == reflect.Func {
		return r.processLambdaSection(tkn, v.Interface(), parents)
	}

	empty, supported := v.Empty()
	if !supported {
		return ErrUnsupportedType
	}

	if empty {
		r.finishSectionLine(tkn, false)
		return nil
	}

	switch v.Kind() {
	case reflect.Bool:
		err = r.renderContext(tkn.Template, parents)
	case reflect.Array, reflect.Slice:
		err = r.renderList(tkn, v, parents)
	default:
		err = r.renderChild(tkn.Template, v, parents)
	}

	if err != nil {
		return err
	}

	r.finishSectionLine(tkn, true)
	return nil
}

func (r *Renderer) renderChild(t *syntax.Template, v data.Value, parents []contextFrame) (err error) {
	var (
		stack [8]contextFrame
		next  []contextFrame
		frame = contextFrame{a: r.a, value: r.value}
		n     = len(parents)
	)

	switch {
	case n < len(stack):
		copy(stack[:], parents)
		stack[n] = frame
		next = stack[:n+1]
	default:
		next = make([]contextFrame, n+1)
		copy(next, parents)
		next[n] = frame
	}

	return renderReflected(t, v, r.buf, r.cache, next, r.state)
}

func (r *Renderer) renderList(tkn *syntax.Token, v data.Value, parents []contextFrame) (err error) {
	child := rp.Get()
	defer rp.Put(child)
	child.t = tkn.Template
	child.buf = r.buf
	child.cache = r.cache
	child.state = r.state
	child.parents = append(child.parents[:0], parents...)
	child.parents = append(child.parents, contextFrame{a: r.a, value: r.value})
	for i := 0; i < v.Len(); i++ {
		if child.state.indent != "" && !tkn.Standalone {
			*child.state.lineStart = false
		}

		if err = child.renderValue(v.Index(i)); err != nil {
			return err
		}
	}

	return nil
}

func (r *Renderer) processInvertedSection(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (err error) {
	if !tkn.Standalone {
		r.emitLineIndent()
	}

	var v data.Value
	if v, err = r.lookup(tkn.Key, get, parents); err != nil {
		return err
	}

	var ok bool
	if v, ok = v.Indirect(); !ok {
		return ErrUnsupportedType
	}

	if v.Provider() {
		r.finishSectionLine(tkn, false)
		return nil
	}

	if v.Kind() == reflect.Func {
		isNil, supported := classifyLambda(v.Interface())
		if !supported {
			return ErrUnsupportedType
		}

		if !isNil {
			r.finishSectionLine(tkn, false)
			return nil
		}

		if err = r.renderContext(tkn.Template, parents); err != nil {
			return err
		}

		r.finishSectionLine(tkn, true)
		return nil
	}

	empty, supported := v.Empty()
	if !supported {
		return ErrUnsupportedType
	}

	if !empty {
		r.finishSectionLine(tkn, false)
		return nil
	}

	if err = r.renderContext(tkn.Template, parents); err != nil {
		return err
	}

	r.finishSectionLine(tkn, true)
	return nil
}

func (r *Renderer) finishSectionLine(tkn *syntax.Token, rendered bool) {
	if r.state.indent == "" {
		return
	}

	if tkn.CloseStandalone {
		*r.state.lineStart = true
		return
	}

	if !rendered {
		*r.state.lineStart = false
	}
}

func (r *Renderer) processPartial(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (err error) {
	if r.state.partialDepth >= maxPartialDepth {
		return fmt.Errorf("render partial: max recursion depth (%d) exceeded: %w", maxPartialDepth, ErrInvalidSyntax)
	}

	child, ok, err := r.resolvePartialTemplate(tkn, get, parents)
	if err != nil || !ok {
		return err
	}

	return r.renderChildTemplate(child, tkn, parents, r.state)
}

func (r *Renderer) processBlock(tkn *syntax.Token, parents []contextFrame) (err error) {
	if r.state.partialDepth >= maxPartialDepth {
		return fmt.Errorf("render block: max recursion depth (%d) exceeded: %w", maxPartialDepth, ErrInvalidSyntax)
	}

	tmpl := tkn.Template
	if override, ok := r.state.blocks.lookup(tkn.Key); ok {
		tmpl = override
	}

	return r.renderChildTemplate(tmpl, tkn, parents, r.state)
}

func (r *Renderer) processParent(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (err error) {
	if r.state.partialDepth >= maxPartialDepth {
		return fmt.Errorf("render parent: max recursion depth (%d) exceeded: %w", maxPartialDepth, ErrInvalidSyntax)
	}

	parentTmpl, ok, err := r.resolvePartialTemplate(tkn, get, parents)
	if err != nil || !ok {
		return err
	}

	next := r.state
	if len(tkn.Blocks) > 0 {
		scope := blockScope{
			overrides: tkn.Blocks,
			parent:    r.state.blocks,
		}
		next.blocks = &scope
	}

	return r.renderChildTemplate(parentTmpl, tkn, parents, next)
}

func (r *Renderer) resolvePartialTemplate(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (child *syntax.Template, ok bool, err error) {
	if !tkn.Dynamic {
		return tkn.Template, tkn.Template != nil, nil
	}

	var name string
	if name, ok, err = r.resolveDynamicPartialName(tkn, get, parents); err != nil || !ok {
		return nil, false, err
	}

	return r.state.tmpl.loadDynamicPartial(name)
}

func (r *Renderer) resolveDynamicPartialName(tkn *syntax.Token, get func(string) interface{}, parents []contextFrame) (name string, ok bool, err error) {
	if get == nil {
		return r.resolveReflectedDynamicName(tkn, parents)
	}

	switch m := r.scalarMap.(type) {
	case StringMap:
		val, found := m[tkn.Key]
		if found {
			return val, true, nil
		}

		if tkn.Key == "." || len(parents) == 0 {
			return "", false, nil
		}

		return r.extractDynamicName(r.lookupFallback(tkn.Key, parents))
	case BytesMap:
		_, found := m[tkn.Key]
		if found || tkn.Key == "." || len(parents) == 0 {
			return "", false, nil
		}

		return r.extractDynamicName(r.lookupFallback(tkn.Key, parents))
	}

	if val := get(tkn.Key); val != nil {
		if s, isStr := val.(string); isStr {
			return s, true, nil
		}

		return r.extractDynamicName(r.cache.MakeValue(val))
	}

	if tkn.Key == "." || (!tkn.Path && len(parents) == 0) {
		return "", false, nil
	}

	v, found := r.lookupProviderMiss(tkn.Key, get, parents)
	if !found {
		return "", false, nil
	}

	return r.extractDynamicName(v)
}

func (r *Renderer) resolveReflectedDynamicName(tkn *syntax.Token, parents []contextFrame) (name string, ok bool, err error) {
	if !tkn.Path && r.value.Kind() == reflect.Map {
		switch m := r.value.Interface().(type) {
		case map[string]interface{}:
			val, found := m[tkn.Key]
			if found {
				if s, isStr := val.(string); isStr {
					return s, true, nil
				}

				return r.extractDynamicName(r.cache.MakeValue(val))
			}

			if len(parents) == 0 {
				return "", false, nil
			}

			return r.extractDynamicName(r.lookupParentValue(tkn.Key, parents))
		case map[string]string:
			val, found := m[tkn.Key]
			if found {
				return val, true, nil
			}

			if len(parents) == 0 {
				return "", false, nil
			}

			return r.extractDynamicName(r.lookupParentValue(tkn.Key, parents))
		case map[string][]byte:
			_, found := m[tkn.Key]
			if found || len(parents) == 0 {
				return "", false, nil
			}

			return r.extractDynamicName(r.lookupParentValue(tkn.Key, parents))
		}

		v, found := r.value.LookupKey(tkn.Key)
		if !found && len(parents) > 0 {
			v = r.lookupParentValue(tkn.Key, parents)
		}

		return r.extractDynamicName(v)
	}

	if tkn.Key == "." {
		return r.extractDynamicName(r.value)
	}

	if len(parents) == 0 {
		return r.extractDynamicName(r.value.LookupResolved(tkn.Key))
	}

	return r.extractDynamicName(r.lookupReflected(tkn.Key, parents))
}

func (r *Renderer) extractDynamicName(v data.Value) (name string, ok bool, err error) {
	if v, ok = v.Indirect(); !ok {
		return "", false, ErrUnsupportedType
	}

	if v.Provider() {
		return "", false, nil
	}

	if s, found := v.String(); found {
		return s, true, nil
	}

	return "", false, nil
}

func (r *Renderer) renderChildTemplate(child *syntax.Template, tkn *syntax.Token, parents []contextFrame, next renderState) (err error) {
	if child == nil {
		return nil
	}

	next.partialDepth++
	if r.state.indent == "" && tkn.Indent == "" {
		startLen := r.buf.Len()
		if err = r.renderContextWithState(child, parents, next); err != nil {
			return err
		}

		r.renderBlockCloseNewline(tkn, startLen)
		return nil
	}

	if r.state.indent != "" && !tkn.Standalone {
		r.emitLineIndent()
		next.indent = ""
		next.lineStart = nil
		startLen := r.buf.Len()
		if err = r.renderContextWithState(child, parents, next); err != nil {
			return err
		}

		if r.renderBlockCloseNewline(tkn, startLen) || tkn.CloseStandalone {
			*r.state.lineStart = true
		}

		return nil
	}

	lineStart := true
	next.indent = r.state.indent + tkn.Indent
	next.lineStart = &lineStart
	startLen := r.buf.Len()
	if err = r.renderContextWithState(child, parents, next); err != nil {
		return err
	}

	if r.renderBlockCloseNewline(tkn, startLen) {
		lineStart = true
	}

	if r.state.indent != "" {
		switch {
		case tkn.Kind == syntax.KindPartial || tkn.CloseStandalone:
			*r.state.lineStart = true
		default:
			*r.state.lineStart = lineStart
		}
	}

	return nil
}

func (r *Renderer) renderBlockCloseNewline(tkn *syntax.Token, startLen int) (appended bool) {
	if tkn.Kind != syntax.KindBlock || !tkn.CloseStandalone || tkn.CloseNewline == "" {
		return false
	}

	if r.buf.Len() <= startLen || r.buf.Bytes()[r.buf.Len()-1] == '\n' {
		return false
	}

	r.buf.WriteString(tkn.CloseNewline)
	return true
}

func (r *Renderer) processLambdaSection(tkn *syntax.Token, val interface{}, parents []contextFrame) (err error) {
	var (
		out      string
		hasOut   bool
		rendered bool
	)

	switch fn := val.(type) {
	case func(string) string:
		if fn == nil {
			r.finishSectionLine(tkn, false)
			return nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return err
		}

		out = fn(string(r.t.Source[tkn.Start:tkn.End]))
		hasOut = true
	case func(string) (string, error):
		if fn == nil {
			r.finishSectionLine(tkn, false)
			return nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return err
		}

		if out, err = fn(string(r.t.Source[tkn.Start:tkn.End])); err != nil {
			return err
		}

		hasOut = true
	case func(string, func(string) (string, error)) (string, error):
		if fn == nil {
			r.finishSectionLine(tkn, false)
			return nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return err
		}

		raw := string(r.t.Source[tkn.Start:tkn.End])
		if out, err = callSectionRenderErr(fn, raw, tkn.OpenDelim, tkn.CloseDelim, r.a, r.value, r.cache, parents, r.state); err != nil {
			return err
		}

		rendered = true
	case func(string, func(string) string) string:
		if fn == nil {
			r.finishSectionLine(tkn, false)
			return nil
		}

		if err = r.checkLambdaDepth(); err != nil {
			return err
		}

		raw := string(r.t.Source[tkn.Start:tkn.End])
		if out, err = callSectionRender(fn, raw, tkn.OpenDelim, tkn.CloseDelim, r.a, r.value, r.cache, parents, r.state); err != nil {
			return err
		}

		rendered = true
	default:
		return ErrUnsupportedType
	}

	if hasOut {
		if err = r.renderSectionLambdaOutput(tkn, []byte(out), parents); err != nil {
			return err
		}

		r.finishSectionLine(tkn, true)
		return nil
	}

	if rendered {
		r.writeText([]byte(out))
		r.finishSectionLine(tkn, true)
	}

	return nil
}

func (r *Renderer) renderSectionLambdaOutput(tkn *syntax.Token, source []byte, parents []contextFrame) (err error) {
	if len(source) == 0 {
		return nil
	}

	partials, baseDir, _ := templatePartialSettings(r.state.tmpl)
	var tmpl syntax.Template
	if tmpl, err = syntax.ParseWithDelimiters(source, tkn.OpenDelim, tkn.CloseDelim, partials, baseDir); err != nil {
		return wrapSyntaxError(err)
	}

	next := r.state
	next.partialDepth++
	return r.renderContextWithState(&tmpl, parents, next)
}

func (r *Renderer) renderContext(t *syntax.Template, parents []contextFrame) (err error) {
	return r.renderContextWithState(t, parents, r.state)
}

func (r *Renderer) renderContextWithState(t *syntax.Template, parents []contextFrame, state renderState) (err error) {
	if r.a != nil {
		return render(t, r.a, r.buf, r.cache, parents, state)
	}

	child := Renderer{
		t:     t,
		buf:   r.buf,
		cache: r.cache,
		value: r.value,
		state: state,
	}
	return child.renderWithParents(nil, parents)
}

// ForEach renders the template using fn to resolve each requested key.
func (r *Renderer) ForEach(fn func(string) interface{}) (err error) {
	return r.forEach(fn, nil)
}

func (r *Renderer) forEach(fn func(string) interface{}, scalarMap interface{}) (err error) {
	if r.forEachSet {
		return ErrForEachSet
	}

	if r.t == nil {
		if p, ok := r.scalarMap.(*probeState); ok {
			if fn != nil {
				if v := fn(p.key); v != nil {
					p.value = v
					p.found = true
				}
			}

			return nil
		}
	}

	r.forEachSet = fn != nil
	r.scalarMap = scalarMap
	// Keep provider callbacks on the stack instead of retaining them in the pool.
	return r.render(fn)
}
