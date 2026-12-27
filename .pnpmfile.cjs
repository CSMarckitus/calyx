// TypeScript 7 has no JavaScript API at "typescript", and openapi-typescript needs that API to
// make the types. So openapi-typescript gets its own TypeScript 5.9 in place of the peer
// dependency, and the workspace keeps TypeScript 7 for tsc.
function readPackage(pkg) {
  if (pkg.name === "openapi-typescript") {
    delete pkg.peerDependencies?.typescript;
    pkg.dependencies = { ...pkg.dependencies, typescript: "5.9.3" };
  }
  return pkg;
}

module.exports = { hooks: { readPackage } };
