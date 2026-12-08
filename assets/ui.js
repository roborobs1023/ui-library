/**
 * ui.js — the library's only script.
 *
 * It is an ES module loaded by ui.Links (or your own <script type="module">).
 * It does four small things that CSS cannot:
 *
 * 1. Initialises the Open Props UI toast manager and indeterminate checkboxes
 *    (both need JavaScript-only DOM APIs), and re-applies indeterminate
 *    checkboxes after htmx swaps in new markup.
 * 2. Provides an invoker-commands fallback for browsers without
 *    `command`/`commandfor` support, so dialog and toast triggers work there
 *    too. Browsers with native support are left alone.
 * 3. Implements `data-ui-busy`, which sets aria-busy on a target while a form
 *    submits. Open Props UI renders a spinner for [aria-busy="true"].
 *
 * `ToastManager` renders #toast-manager without OPUI's `popover` attribute, so
 * there is no popover to open here; ui.css keeps the container displayed. See
 * the note in assets/ui.css.
 *
 * No dependencies, no build step, no globals.
 */

import { initCheckbox, activateIndeterminate } from "./opui-checkbox.js"
import { initToastManager } from "./opui-toast.js"

// CommandEvent only exists where invoker commands are implemented; checking the
// reflected properties too avoids trusting a partial implementation.
const HAS_INVOKER_COMMANDS = typeof window.CommandEvent === "function" && "command" in HTMLButtonElement.prototype
const BUSY_SELECTOR = "form[data-ui-busy]"

/*
 * OPUI's toast module binds its `command` listener with
 * document.getElementById("toast-manager") at import time. If the manager is
 * not in the served markup yet the module binds nothing and toasts are
 * silently dropped, so ToastManager must be rendered with the page.
 */
function initToasts() {
  initToastManager()
}

function scanIndeterminate() {
  activateIndeterminate()
}

function initSwapHooks() {
  // htmx 4 event names: htmx:after:swap for swaps, htmx:after:process after new
  // content is initialised. Both can introduce checkboxes.
  document.addEventListener("htmx:after:swap", scanIndeterminate)
  document.addEventListener("htmx:after:process", scanIndeterminate)
}

function dispatchCommand(target, command, source) {
  const event = new Event("command", { bubbles: true })
  event.command = command
  event.source = source
  target.dispatchEvent(event)
}

function runBuiltInCommand(target, command) {
  if (!(target instanceof HTMLDialogElement)) return
  switch (command) {
    case "show-modal":
      target.showModal()
      break
    case "show":
      target.show()
      break
    case "close":
    case "request-close":
      target.close()
      break
  }
}

/*
 * Fallback for browsers without Invoker Commands: reproduce the two effects a
 * native trigger has, dispatch the `command` event (so OPUI's toast manager
 * receives it) and run the dialog methods. Clicks on popover triggers are left
 * to the browser's own popover-activation behaviour.
 *
 * The trigger does not have to be a <button>: any element carrying commandfor
 * works here, which is also how the fallback is tested.
 *
 * The work is deferred by one task and skipped if the target already received a
 * `command` event, so a browser that does implement invoker commands cannot
 * fire twice when the feature test above is wrong.
 */
function initInvokerFallback() {
  if (HAS_INVOKER_COMMANDS) return
  document.addEventListener("click", (event) => {
    const trigger = event.target.closest?.("[commandfor]")
    if (!trigger) return
    const target = document.getElementById(trigger.getAttribute("commandfor"))
    if (!target) return
    const command = trigger.getAttribute("command") || ""
    let handled = false
    const onCommand = () => {
      handled = true
    }
    target.addEventListener("command", onCommand, { once: true })
    setTimeout(() => {
      target.removeEventListener("command", onCommand)
      if (handled) return
      dispatchCommand(target, command, trigger)
      runBuiltInCommand(target, command)
    }, 0)
  })
}

function busyTarget(form) {
  const selector = form.getAttribute("data-ui-busy")
  if (!selector) return form
  return document.querySelector(selector)
}

function clearBusy() {
  document.querySelectorAll('[aria-busy="true"]').forEach((el) => {
    if (el.closest("[data-ui-busy], form[data-ui-busy]") || el.matches("[data-ui-busy-target]")) {
      el.removeAttribute("aria-busy")
    }
  })
}

function initBusy() {
  document.addEventListener(
    "submit",
    (event) => {
      const form = event.target
      if (!(form instanceof HTMLFormElement) || !form.matches(BUSY_SELECTOR)) return
      const target = busyTarget(form)
      if (target) target.setAttribute("aria-busy", "true")
    },
    true,
  )

  document.addEventListener("htmx:after:request", clearBusy)
  document.addEventListener("htmx:response:error", clearBusy)
  document.addEventListener("htmx:error", clearBusy)
  document.addEventListener("pageshow", clearBusy)
  document.addEventListener("reset", clearBusy)
}

initToasts()
initCheckbox()
initSwapHooks()
initInvokerFallback()
initBusy()
