import type { ReactNode } from "react";

export function PagePlaceholder({
  title,
  description,
  todo,
  children,
}: {
  title: string;
  description: string;
  todo: string[];
  children?: ReactNode;
}) {
  return (
    <section className="flex flex-col gap-4 p-8">
      <header>
        <h1 className="text-2xl font-semibold">{title}</h1>
        <p className="mt-1 opacity-70">{description}</p>
      </header>
      {children}
      <div className="rounded-lg border border-dashed border-black/20 p-4 text-sm dark:border-white/20">
        <p className="mb-2 font-medium">TODO</p>
        <ul className="list-disc space-y-1 pl-5 opacity-80">
          {todo.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ul>
      </div>
    </section>
  );
}
