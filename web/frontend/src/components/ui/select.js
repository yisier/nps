import { defineComponent, h } from 'vue'
import {
  SelectRoot,
  SelectTrigger as SelectTriggerPrimitive,
  SelectValue as SelectValuePrimitive,
  SelectIcon as SelectIconPrimitive,
  SelectPortal,
  SelectContent as SelectContentPrimitive,
  SelectViewport,
  SelectItem as SelectItemPrimitive,
  SelectItemText,
  SelectItemIndicator,
  SelectGroup as SelectGroupPrimitive,
  SelectLabel as SelectLabelPrimitive,
  SelectSeparator as SelectSeparatorPrimitive,
} from 'reka-ui'
import { Check, ChevronDown } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

export const Select = SelectRoot
export const SelectValue = SelectValuePrimitive
export const SelectGroup = SelectGroupPrimitive

export const SelectTrigger = defineComponent({
  name: 'SelectTrigger',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        SelectTriggerPrimitive,
        {
          ...attrs,
          class: cn(
            'flex h-9 w-full items-center justify-between gap-2 rounded-md border border-input bg-background px-3 py-2 text-sm whitespace-nowrap shadow-xs transition-[color,box-shadow] outline-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 data-[placeholder]:text-muted-foreground [&>span]:line-clamp-1',
            props.class
          ),
        },
        {
          default: () => [
            slots.default?.(),
            h(
              SelectIconPrimitive,
              { asChild: true },
              { default: () => h(ChevronDown, { class: 'size-4 opacity-50' }) }
            ),
          ],
        }
      )
  },
})

export const SelectContent = defineComponent({
  name: 'SelectContent',
  inheritAttrs: false,
  props: {
    class: { type: [String, Array, Object], default: undefined },
    position: { type: String, default: 'popper' },
    sideOffset: { type: Number, default: 4 },
  },
  setup(props, { slots, attrs }) {
    return () =>
      h(SelectPortal, null, {
        default: () =>
          h(
            SelectContentPrimitive,
            {
              position: props.position,
              sideOffset: props.sideOffset,
              ...attrs,
              class: cn(
                'relative z-50 max-h-80 min-w-[8rem] overflow-hidden rounded-md border bg-popover text-popover-foreground shadow-md data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95',
                props.class
              ),
            },
            {
              default: () =>
                h(SelectViewport, { class: 'p-1' }, { default: () => slots.default?.() }),
            }
          ),
      })
  },
})

export const SelectItem = defineComponent({
  name: 'SelectItem',
  inheritAttrs: false,
  props: {
    value: { type: [String, Number], required: true },
    disabled: { type: Boolean, default: false },
    class: { type: [String, Array, Object], default: undefined },
  },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        SelectItemPrimitive,
        {
          ...attrs,
          value: props.value,
          disabled: props.disabled,
          class: cn(
            'relative flex w-full cursor-default items-center gap-2 rounded-sm py-1.5 pr-8 pl-2 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50',
            props.class
          ),
        },
        {
          default: () => [
            h(SelectItemText, null, { default: () => slots.default?.() }),
            h(
              SelectItemIndicator,
              { class: 'absolute right-2 flex size-3.5 items-center justify-center' },
              { default: () => h(Check, { class: 'size-4' }) }
            ),
          ],
        }
      )
  },
})

export const SelectLabel = defineComponent({
  name: 'SelectLabel',
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots }) {
    return () =>
      h(
        SelectLabelPrimitive,
        { class: cn('px-2 py-1.5 text-xs font-medium text-muted-foreground', props.class) },
        { default: () => slots.default?.() }
      )
  },
})

export const SelectSeparator = defineComponent({
  name: 'SelectSeparator',
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props) {
    return () =>
      h(SelectSeparatorPrimitive, { class: cn('-mx-1 my-1 h-px bg-border', props.class) })
  },
})
