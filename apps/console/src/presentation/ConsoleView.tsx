import { useForm } from "react-hook-form";
import type { ProductDraft } from "../domain/productDraft";
import type { Product } from "../usecase/ports";

type Props = {
  signedIn: boolean;
  subject: string;
  tenantName: string;
  products: Product[];
  error: string;
  onLogin: () => void;
  onLogout: () => void;
  onCreate: (draft: ProductDraft) => void;
};

export function ConsoleView(props: Props) {
  const form = useForm<ProductDraft>({
    defaultValues: { sku: "", name: "", priceCents: 0, currency: "JPY" },
  });

  if (!props.signedIn) {
    return (
      <main className="mx-auto max-w-xl p-8">
        <h1 className="text-2xl font-semibold">estante console</h1>
        <p className="mt-2 text-stone-600">Cognito の認可コード + PKCE でログインします。</p>
        <button className="mt-6 rounded bg-stone-900 px-4 py-2 text-white" onClick={props.onLogin}>
          ログイン
        </button>
      </main>
    );
  }

  return (
    <main className="mx-auto max-w-3xl p-8">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">estante console</h1>
        <button className="text-sm underline" onClick={props.onLogout}>
          ログアウト
        </button>
      </header>
      <p className="mt-2 text-sm text-stone-600">
        {props.subject} / {props.tenantName || "所属なし"}
      </p>
      <form
        className="mt-6 grid gap-3 rounded border border-stone-300 bg-white p-4"
        onSubmit={form.handleSubmit((values) => {
          props.onCreate({ ...values, priceCents: Number(values.priceCents) });
          form.reset({ sku: "", name: "", priceCents: 0, currency: "JPY" });
        })}
      >
        <input className="rounded border px-3 py-2" placeholder="SKU" {...form.register("sku")} />
        <input className="rounded border px-3 py-2" placeholder="商品名" {...form.register("name")} />
        <input className="rounded border px-3 py-2" type="number" {...form.register("priceCents", { valueAsNumber: true })} />
        <button className="rounded bg-stone-900 px-4 py-2 text-white" type="submit">
          商品を作成
        </button>
        {props.error ? <p className="text-sm text-red-700">{props.error}</p> : null}
      </form>
      <ul className="mt-6 space-y-2">
        {props.products.map((product) => (
          <li key={product.id} className="rounded border border-stone-200 bg-white px-4 py-3">
            {product.name} ({product.sku}) {product.priceCents} {product.currency}
          </li>
        ))}
      </ul>
    </main>
  );
}
