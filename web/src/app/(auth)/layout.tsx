export default function AuthLayout({ children }: LayoutProps<"/">) {
  return <main className="mx-auto flex w-full max-w-md flex-1 flex-col justify-center">{children}</main>;
}
