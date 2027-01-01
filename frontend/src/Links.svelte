<script lang="ts">
  import { Container, Row } from '@sveltestrap/sveltestrap'
  import BGLogo from '/src/libs/BackgroundLogo.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import { Card } from '@sveltestrap/sveltestrap'
  let { hidden = $bindable(false) } = $props()
</script>

<BGLogo {hidden} url="notifiarr">
  <Container fluid>
    <Row>
      <h1>{$_('words.Resources')}</h1>
      <Card body color="danger">{$_('incompletePage')}</Card>
      <p>Starr apps, unpackerr, notifiarr, autobrr, others.</p>
    </Row>
  </Container>
</BGLogo>
