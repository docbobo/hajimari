<script lang="ts">
    import { onMount } from "svelte";

    let { name }: { name: string } = $props();

    let now: Date = $state(new Date());

    const weekdays: string[] = ["SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"];
    const months: string[] = [
        "JAN",
        "FEB",
        "MAR",
        "APR",
        "MAY",
        "JUN",
        "JUL",
        "AUG",
        "SEP",
        "OCT",
        "NOV",
        "DEC",
    ];

    const day = $derived(weekdays[now.getDay()]);
    const month = $derived(months[now.getMonth()]);
    const date = $derived(String(now.getDate()).padStart(2, "0"));
    const greeting = $derived(greetingText(now.getHours(), name));

    function greetingText(hours: number, name: string) {
        let greeting: string;
        switch (Math.floor(hours / 6)) {
            case 0:
                greeting = "Good night";
                break;
            case 1:
                greeting = "Good morning";
                break;
            case 2:
                greeting = "Good afternoon";
                break;
            default:
                greeting = "Good evening";
                break;
        }

        return `${greeting}, ${name}!`;
    }

    onMount(() => {
        const interval = setInterval(() => {
            now = new Date();
        }, 30000);

        return () => {
            clearInterval(interval);
        };
    });
</script>

<section>
    <h1>{greeting}</h1>
    <h2>{day}, {month} {date}</h2>
</section>

<style>
    section {
        z-index: 1;
    }
</style>
