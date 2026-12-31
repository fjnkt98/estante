export const title = "API tenant isolation on one pooled connection";

export const state = (v) => {
  const pcs = Object.values(v.pc);
  if (pcs.every((p) => p === "done")) return "Both requests finished";
  if (v.holder === "none" || v.holder == null) return "Connection free";
  const holder = v.holder;
  const step = v.pc[holder] ?? v.pc[String(holder)];
  if (step === "held") return "Connection held, no transaction";
  if (step === "begun") return "Transaction open, tenant unset";
  if (step === "tenantSet") return "Tenant set for this transaction";
  if (step === "read") return "Read finished under that tenant";
  if (step === "committed") return "Committed, tenant setting cleared";
  return "Request in progress";
};

export const step = (action, from, to) => {
  if (action === "Done") return null;
  if (action.startsWith("Acquire")) return "a request takes the pooled connection";
  if (action.startsWith("BeginTx")) return "WithTenant begins a transaction";
  if (action.startsWith("SetTenantLocal")) return "WithTenant sets app.tenant_id for this transaction";
  if (action.startsWith("ReadVisible")) return "the catalog or search query runs under RLS";
  if (action.startsWith("CommitTx")) return "WithTenant commits and drops the local tenant";
  if (action.startsWith("Release")) return "the connection returns to the pool";
  return action;
};

export const group = (v) => {
  const pcs = Object.values(v.pc);
  if (pcs.every((p) => p === "done")) return "done";
  if (v.inTx) return "in-transaction";
  return "idle";
};

export const colors = {
  idle: "blue",
  "in-transaction": "teal",
  done: "purple",
};
