<script setup lang="ts">
import { computed, ref } from "vue";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";

type KeyAction =
  | "digit"
  | "operator"
  | "dot"
  | "equals"
  | "clear"
  | "backspace";

const expression = ref("");
const result = ref("0");
const error = ref("");
const isBusy = ref(false);

const keys: Array<{
  label: string;
  action: KeyAction;
  variant?:
    | "default"
    | "destructive"
    | "outline"
    | "secondary"
    | "ghost"
    | "link";
  class?: string;
}> = [
  { label: "C", action: "clear", variant: "ghost" },
  { label: "DEL", action: "backspace", variant: "ghost" },
  { label: "/", action: "operator", variant: "outline" },
  { label: "*", action: "operator", variant: "outline" },
  { label: "7", action: "digit" },
  { label: "8", action: "digit" },
  { label: "9", action: "digit" },
  { label: "-", action: "operator", variant: "outline" },
  { label: "4", action: "digit" },
  { label: "5", action: "digit" },
  { label: "6", action: "digit" },
  { label: "+", action: "operator", variant: "outline" },
  { label: "1", action: "digit" },
  { label: "2", action: "digit" },
  { label: "3", action: "digit" },
  { label: "=", action: "equals", variant: "default", class: "row-span-2" },
  { label: "0", action: "digit", class: "col-span-2" },
  { label: ".", action: "dot" },
];

const displayExpression = computed(() =>
  expression.value === "" ? "0" : expression.value,
);

const isOperator = (value: string) => ["+", "-", "*", "/"].includes(value);

const appendDigit = (value: string) => {
  error.value = "";
  expression.value += value;
};

const appendOperator = (value: string) => {
  error.value = "";
  if (expression.value === "" && value !== "-") {
    return;
  }

  const last = expression.value.slice(-1);
  if (isOperator(last)) {
    expression.value = expression.value.slice(0, -1) + value;
    return;
  }

  expression.value += value;
};

const appendDot = () => {
  error.value = "";
  const parts = expression.value.split(/[-+*/]/);
  const current = parts[parts.length - 1];
  if (current.includes(".")) {
    return;
  }
  expression.value += current === "" ? "0." : ".";
};

const clearAll = () => {
  expression.value = "";
  result.value = "0";
  error.value = "";
};

const backspace = () => {
  expression.value = expression.value.slice(0, -1);
};

const formatResult = (value: number) => {
  if (Number.isInteger(value)) {
    return value.toString();
  }
  return value
    .toFixed(8)
    .replace(/\.0+$/, "")
    .replace(/(\.\d+?)0+$/, "$1");
};

const evaluate = async () => {
  const trimmed = expression.value.trim();
  if (trimmed === "") {
    return;
  }
  if (isOperator(trimmed.slice(-1))) {
    error.value = "Finish the expression with a number.";
    return;
  }

  isBusy.value = true;
  error.value = "";

  try {
    const response = await fetch("/api/calc", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ expression: trimmed }),
    });

    const responseText = await response.text();
    const payload = responseText ? JSON.parse(responseText) : null;

    if (!response.ok) {
      throw new Error(
        payload?.error ?? `Calculation failed (${response.status})`,
      );
    }

    if (!payload || typeof payload.result !== "number") {
      throw new Error("Invalid response from server");
    }

    const formatted = formatResult(payload.result);
    result.value = formatted;
    expression.value = formatted;
  } catch (err) {
    error.value = err instanceof Error ? err.message : "Calculation failed";
  } finally {
    isBusy.value = false;
  }
};

const handleKey = (key: (typeof keys)[number]) => {
  switch (key.action) {
    case "digit":
      appendDigit(key.label);
      break;
    case "operator":
      appendOperator(key.label);
      break;
    case "dot":
      appendDot();
      break;
    case "equals":
      void evaluate();
      break;
    case "clear":
      clearAll();
      break;
    case "backspace":
      backspace();
      break;
    default:
      break;
  }
};
</script>

<template>
  <main class="relative min-h-screen overflow-hidden px-6 py-14">
    <div class="ambient-orb orange" aria-hidden="true"></div>
    <div class="ambient-orb rose" aria-hidden="true"></div>

    <div class="relative z-10 mx-auto flex w-full max-w-xl flex-col gap-6">
      <header class="space-y-2">
        <p
          class="text-sm font-semibold uppercase tracking-[0.3em] text-muted-foreground"
        >
          Nucleus Calc
        </p>
        <h1 class="text-4xl font-semibold tracking-tight">
          Orbital calculator
        </h1>
      </header>

      <Card class="relative overflow-hidden">
        <CardHeader class="border-b border-border">
          <CardTitle>Expression</CardTitle>
          <div class="rounded-lg border border-border bg-muted px-4 py-3">
            <div
              class="text-xs uppercase tracking-[0.2em] text-muted-foreground"
            >
              Live input
            </div>
            <div class="mt-1 text-2xl font-semibold tracking-tight">
              {{ displayExpression }}
            </div>
          </div>
        </CardHeader>

        <CardContent class="space-y-3 pt-4">
          <div>
            <label
              class="text-xs uppercase tracking-[0.2em] text-muted-foreground"
              >Result</label
            >
            <Input
              class="mt-2 text-xl font-semibold"
              :value="isBusy ? 'Calculating...' : result"
              readonly
            />
          </div>
          <p v-if="error" class="text-sm text-blue-600">{{ error }}</p>
        </CardContent>

        <CardFooter class="pt-4">
          <div class="grid w-full grid-cols-4 gap-3">
            <Button
              v-for="key in keys"
              :key="key.label"
              :variant="key.variant ?? 'default'"
              :class="[key.class, 'bg-blue-600 text-white hover:bg-blue-500']"
              @click="handleKey(key)"
            >
              {{ key.label }}
            </Button>
          </div>
        </CardFooter>
      </Card>
    </div>
  </main>
</template>
