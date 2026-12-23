import { defineComponent, h, mergeProps } from 'vue'
import { cn } from '@/lib/utils'

const inputClass =
  'flex h-9 w-full min-w-0 rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-xs transition-[color,box-shadow] outline-none placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-destructive/20'

export const Input = defineComponent({
  name: 'Input',
  inheritAttrs: false,
  props: {
    modelValue: { type: [String, Number], default: '' },
    class: { type: [String, Array, Object], default: undefined },
  },
  emits: ['update:modelValue'],
  setup(props, { slots, attrs, emit }) {
    return () =>
      h(
        'input',
        mergeProps(attrs, {
          value: props.modelValue,
          class: cn(inputClass, props.class),
          onInput: (event) => emit('update:modelValue', event.target.value),
        })
      )
  },
})

export const Textarea = defineComponent({
  name: 'Textarea',
  inheritAttrs: false,
  props: {
    modelValue: { type: [String, Number], default: '' },
    class: { type: [String, Array, Object], default: undefined },
  },
  emits: ['update:modelValue'],
  setup(props, { slots, attrs, emit }) {
    return () =>
      h(
        'textarea',
        mergeProps(attrs, {
          value: props.modelValue,
          class: cn(
            inputClass,
            'min-h-20 resize-y py-2 leading-relaxed focus-visible:border-ring',
            props.class
          ),
          onInput: (event) => emit('update:modelValue', event.target.value),
        })
      )
  },
})

export const Label = defineComponent({
  name: 'Label',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        'label',
        {
          ...attrs,
          class: cn(
            'flex items-center gap-2 text-sm leading-none font-medium select-none',
            props.class
          ),
        },
        slots.default?.()
      )
  },
})
