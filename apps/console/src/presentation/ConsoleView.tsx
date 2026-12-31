import { useForm } from "react-hook-form";
import type { ProjectDraft, TenantDraft } from "../domain/onboarding";
import type { ProductDraft } from "../domain/productDraft";
import type { Product } from "../usecase/ports";

type Props = {
  signedIn: boolean;
  subject: string;
  tenantName: string;
  projectCurrency: string;
  step: "login" | "loading" | "tenant" | "project" | "catalog";
  products: Product[];
  error: string;
  onLogin: () => void;
  onLogout: () => void;
  onCreateTenant: (draft: TenantDraft) => void;
  onCreateProject: (draft: ProjectDraft) => void;
  onCreate: (draft: ProductDraft) => void;
};

export function ConsoleView(props: Props) {
  const productForm = useForm<ProductDraft>({
    defaultValues: { sku: "", name: "", priceCents: 0, currency: props.projectCurrency || "JPY" },
  });
  const tenantForm = useForm<TenantDraft>({ defaultValues: { name: "" } });
  const projectForm = useForm<ProjectDraft>({ defaultValues: { language: "ja", currency: "JPY" } });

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
      {props.step === "loading" ? <p className="mt-6 text-sm text-stone-600">読み込み中です</p> : null}
      {props.step === "tenant" ? (
        <form
          className="mt-6 grid gap-3 rounded border border-stone-300 bg-white p-4"
          onSubmit={tenantForm.handleSubmit((values) => props.onCreateTenant(values))}
        >
          <h2 className="text-lg font-medium">テナントを作成</h2>
          <input className="rounded border px-3 py-2" placeholder="表示名" {...tenantForm.register("name")} />
          <button className="rounded bg-stone-900 px-4 py-2 text-white" type="submit">
            テナントを作成
          </button>
          {props.error ? <p className="text-sm text-red-700">{props.error}</p> : null}
        </form>
      ) : null}
      {props.step === "project" ? (
        <form
          className="mt-6 grid gap-3 rounded border border-stone-300 bg-white p-4"
          onSubmit={projectForm.handleSubmit((values) => props.onCreateProject(values))}
        >
          <h2 className="text-lg font-medium">最初の Project を作成</h2>
          <p className="text-sm text-stone-600">種類は development です。</p>
          <select className="rounded border px-3 py-2" {...projectForm.register("language")}>
            <option value="ja">日本語</option>
            <option value="en">English</option>
          </select>
          <select className="rounded border px-3 py-2" {...projectForm.register("currency")}>
            <option value="JPY">JPY</option>
            <option value="USD">USD</option>
          </select>
          <button className="rounded bg-stone-900 px-4 py-2 text-white" type="submit">
            Project を作成
          </button>
          {props.error ? <p className="text-sm text-red-700">{props.error}</p> : null}
        </form>
      ) : null}
      {props.step === "catalog" ? (
        <>
          <form
            className="mt-6 grid gap-3 rounded border border-stone-300 bg-white p-4"
            onSubmit={productForm.handleSubmit((values) => {
              props.onCreate({ ...values, priceCents: Number(values.priceCents), currency: props.projectCurrency || "JPY" });
              productForm.reset({ sku: "", name: "", priceCents: 0, currency: props.projectCurrency || "JPY" });
            })}
          >
            <input className="rounded border px-3 py-2" placeholder="SKU" {...productForm.register("sku")} />
            <input className="rounded border px-3 py-2" placeholder="商品名" {...productForm.register("name")} />
            <input className="rounded border px-3 py-2" type="number" {...productForm.register("priceCents", { valueAsNumber: true })} />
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
        </>
      ) : null}
    </main>
  );
}
