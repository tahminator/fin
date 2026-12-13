import { $ } from "bun";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

import { MIGRATIONS_DIR } from "../../lib/consts";

const MIGRATION_PATTERN = new RegExp(`^${MIGRATIONS_DIR}/(\\d{6})_([a-z0-9_]+)\\.(up|down)\\.sql$`);
const SEED_DIR = `${MIGRATIONS_DIR}/seed`;

type Change = {
  status: string;
  path: string;
};

const { base } = await yargs(hideBin(process.argv))
  .option("base", {
    type: "string",
    describe:
      "Commit the pull request is compared against, usually the merge commit's first parent",
    demandOption: true,
  })
  .strict()
  .parse();

function isMigration(path: string) {
  return MIGRATION_PATTERN.test(path);
}

function isDatabaseFile(path: string) {
  return path.startsWith(`${MIGRATIONS_DIR}/`);
}

async function readChanges(): Promise<Change[]> {
  const output = await $`git diff --name-status --no-renames ${base} HEAD`.text();

  return output
    .split("\n")
    .filter((line) => line.length > 0)
    .map((line) => {
      const [status = "", path = ""] = line.split("\t");

      return { status, path };
    });
}

async function listMigrations(ref: string) {
  const output = await $`git ls-tree --name-only ${ref} ${MIGRATIONS_DIR}/`.text();

  return output.split("\n").filter((path) => path.length > 0 && path !== SEED_DIR);
}

function checkSeparation(changes: Change[]) {
  const errors: string[] = [];
  const migrations = changes.filter(({ path }) => isMigration(path));

  if (migrations.length === 0) {
    return errors;
  }

  const others = changes.filter(({ path }) => !isDatabaseFile(path));
  if (others.length > 0) {
    errors.push(
      `This PR changes migrations, so it must be a DB-only PR. Move these files to a separate PR:\n${others.map(({ path }) => `  - ${path}`).join("\n")}`,
    );
  }

  const rewritten = migrations.filter(({ status }) => status !== "A");
  if (rewritten.length > 0) {
    errors.push(
      `Migrations on main may already be applied in production and must not change. Add a new migration instead of changing:\n${rewritten.map(({ status, path }) => `  - ${status} ${path}`).join("\n")}`,
    );
  }

  return errors;
}

function checkNumbering(paths: string[]) {
  const errors: string[] = [];
  const names = new Map<number, Set<string>>();
  const directions = new Map<string, Set<string>>();

  for (const path of paths) {
    const match = MIGRATION_PATTERN.exec(path);
    if (match === null) {
      errors.push(
        `${path} is not a migration file named NNNNNN_name.up.sql or NNNNNN_name.down.sql.`,
      );
      continue;
    }

    const [, digits = "", name = "", direction = ""] = match;
    const version = Number(digits);
    const key = `${digits}_${name}`;

    names.set(version, (names.get(version) ?? new Set()).add(name));
    directions.set(key, (directions.get(key) ?? new Set()).add(direction));
  }

  for (const [version, versionNames] of names) {
    if (versionNames.size > 1) {
      errors.push(
        `Migration version ${version} is used more than once (${[...versionNames].join(", ")}). Rebase onto main and renumber yours after the latest migration.`,
      );
    }
  }

  for (const [key, keyDirections] of directions) {
    if (!keyDirections.has("up") || !keyDirections.has("down")) {
      errors.push(`${MIGRATIONS_DIR}/${key} needs both an up and a down file.`);
    }
  }

  const versions = [...names.keys()].toSorted((left, right) => left - right);
  const gap = versions.findIndex((version, index) => version !== index + 1);
  if (gap !== -1) {
    errors.push(
      `Migration versions must run 1, 2, 3 and so on without gaps, but version ${gap + 1} is missing.`,
    );
  }

  return errors;
}

async function main() {
  const changes = await readChanges();
  const errors = [...checkSeparation(changes), ...checkNumbering(await listMigrations("HEAD"))];

  if (errors.length > 0) {
    throw new Error(
      `Database migration rules failed. See STYLEGUIDE.md "Database changes".\n\n${errors.join("\n\n")}`,
    );
  }

  console.log("Database migration rules passed.");
}

main()
  .then(() => {
    process.exit(0);
  })
  .catch((e) => {
    console.error(e);
    process.exit(1);
  });
