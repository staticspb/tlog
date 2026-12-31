// Run only on the synthetic HTTP fixtures. No private data or model calls.
import { compressText } from "logpare";
import ctx from "ctxfold";
import { encode } from "@toon-format/toon";
import { prepare } from "tokenfold";
let data = "";
process.stdin.setEncoding("utf8");
for await (const chunk of process.stdin) data += chunk;
const json = data.trimEnd().split("\n").map(x => JSON.parse(x));
const result = {
  ctxfold: ctx.compress(data).text,
  toon: encode(json),
  logpare_summary: compressText(data).formatted,
  tokenfold: (await prepare(data)).output
};
for (const value of Object.values(result)) {
  if (typeof value !== "string") throw Error("unexpected representation");
}
process.stdout.write(JSON.stringify(result));
