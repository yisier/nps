import { defineComponent, h } from 'vue'
import {
  DropdownMenuRoot,
  DropdownMenuTrigger as DropdownMenuTriggerPrimitive,
  DropdownMenuPortal,
  DropdownMenuContent as DropdownMenuContentPrimitive,
  DropdownMenuItem as DropdownMenuItemPrimitive,
  DropdownMenuCheckboxItem as DropdownMenuCheckboxItemPrimitive,
  DropdownMenuItemIndicator,
  DropdownMenuLabel as DropdownMenuLabelPrimitive,
  DropdownMenuSeparator as DropdownMenuSeparatorPrimitive,
  DropdownMenuGroup as DropdownMenuGroupPrimitive,
} from 'reka-ui'
import { Check } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

export const DropdownMenu = DropdownMenuRoot
export const DropdownMenuTrigger = DropdownMenuTriggerPrimitive
export const DropdownMenuGroup = DropdownMenuGroupPrimitive

export const DropdownMenuContent = defineComponent({
  name: 'DropdownMenuContent',
  inheritAttrs: false,
  props: {
    class: { type: [String, Array, Object], default: undefined },
    align: { type: String, default: 'start' },
    sideOffset: { type: Number, default: 4 },
  },
  setup(props, { slots, attrs }) {
    return () =>
      h(DropdownMenuPortal, null, {
        default: () =>
          h(
            DropdownMenuContentPrimitive,
            {
              align: props.align,
              sideOffset: props.sideOffset,
              ...attrs,
              class: cn(
                'z-50 min-w-[8rem] overflow-hidden rounded-md border bg-popover p-1 text-popover-foreground shadow-md data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95',
                props.class
              ),
            },
            { default: () => slots.default?.() }
          ),
      })
  },
})

export const DropdownMenuItem = defineComponent({
  name: 'DropdownMenuItem',
  inheritAttrs: false,
  props: {
    class: { type: [String, Array, Object], default: undefined },
    disabled: { type: Boolean, default: false },
  },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        DropdownMenuItemPrimitive,
        {
          ...attrs,
          disabled: props.disabled,
          class: cn(
            'relative flex cursor-default items-center gap-2 rounded-sm px-2 py-1.5 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*=\'size-\'])]:size-4',
            props.class
          ),
        },
        { default: () => slots.default?.() }
      )
  },
})

export const DropdownMenuCheckboxItem = defineComponent({
  name: 'DropdownMenuCheckboxItem',
  inheritAttrs: false,
  props: {
    class: { type: [String, Array, Object], default: undefined },
    modelValue: { type: Boolean, default: false },
    disabled: { type: Boolean, default: false },
  },
  emits: ['update:modelValue', 'select'],
  setup(props, { slots, attrs, emit }) {
    return () =>
      h(
        DropdownMenuCheckboxItemPrimitive,
        {
          ...attrs,
          modelValue: props.modelValue,
          disabled: props.disabled,
          class: cn(
            'relative flex cursor-default items-center gap-2 rounded-sm py-1.5 pr-2 pl-8 text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50',
            props.class
          ),
          'onUpdate:modelValue': (value) => emit('update:modelValue', value),
          onSelect: (event) => emit('select', event),
        },
        {
          default: () => [
            h(
              'span',
              { class: 'pointer-events-none absolute left-2 flex size-3.5 items-center justify-center' },
              [
                h(
                  DropdownMenuItemIndicator,
                  null,
                  { default: () => h(Check, { class: 'size-4' }) }
                ),
              ]
            ),
            slots.default?.(),
          ],
        }
      )
  },
})

export const DropdownMenuLabel = defineComponent({
  name: 'DropdownMenuLabel',
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots }) {
    return () =>
      h(
        DropdownMenuLabelPrimitive,
        { class: cn('px-2 py-1.5 text-xs font-medium text-muted-foreground', props.class) },
        { default: () => slots.default?.() }
      )
  },
})

export const DropdownMenuSeparator = defineComponent({
  name: 'DropdownMenuSeparator',
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props) {
    return () =>
      h(DropdownMenuSeparatorPrimitive, { class: cn('-mx-1 my-1 h-px bg-border', props.class) })
  },
})
