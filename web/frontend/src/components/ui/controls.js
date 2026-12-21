import { defineComponent, h } from 'vue'
import { SwitchRoot, SwitchThumb, CheckboxRoot, CheckboxIndicator, Separator as SeparatorPrimitive } from 'reka-ui'
import { Check } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

export const Switch = defineComponent({
  name: 'Switch',
  inheritAttrs: false,
  props: {
    modelValue: { type: Boolean, default: false },
    class: { type: [String, Array, Object], default: undefined },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue'],
  setup(props, { attrs, emit }) {
    return () =>
      h(
        SwitchRoot,
        {
          ...attrs,
          modelValue: props.modelValue,
          disabled: props.disabled,
          class: cn(
            'peer inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full border border-transparent shadow-xs transition-all outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 data-[state=checked]:bg-primary data-[state=unchecked]:bg-input',
            props.class
          ),
          'onUpdate:modelValue': (value) => emit('update:modelValue', value),
        },
        {
          default: () =>
            h(SwitchThumb, {
              class:
                'pointer-events-none block size-4 rounded-full bg-background shadow-sm ring-0 transition-transform data-[state=checked]:translate-x-[16px] data-[state=unchecked]:translate-x-0',
            }),
        }
      )
  },
})

export const Checkbox = defineComponent({
  name: 'Checkbox',
  inheritAttrs: false,
  props: {
    modelValue: { type: [Boolean, String], default: false },
    class: { type: [String, Array, Object], default: undefined },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue'],
  setup(props, { attrs, emit }) {
    return () =>
      h(
        CheckboxRoot,
        {
          ...attrs,
          modelValue: props.modelValue,
          disabled: props.disabled,
          class: cn(
            'peer size-4 shrink-0 rounded-[4px] border border-input shadow-xs transition-shadow outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 data-[state=checked]:border-primary data-[state=checked]:bg-primary data-[state=checked]:text-primary-foreground',
            props.class
          ),
          'onUpdate:modelValue': (value) => emit('update:modelValue', value),
        },
        {
          default: () => [
            h(
              CheckboxIndicator,
              { class: 'flex items-center justify-center text-current' },
              { default: () => h(Check, { class: 'size-3.5' }) }
            ),
          ],
        }
      )
  },
})

export const Separator = defineComponent({
  name: 'Separator',
  inheritAttrs: false,
  props: {
    class: { type: [String, Array, Object], default: undefined },
    orientation: { type: String, default: 'horizontal' },
  },
  setup(props, { attrs }) {
    return () =>
      h(SeparatorPrimitive, {
        ...attrs,
        orientation: props.orientation,
        class: cn(
          'shrink-0 bg-border',
          props.orientation === 'horizontal' ? 'h-px w-full' : 'h-full w-px',
          props.class
        ),
      })
  },
})
